# 🏗️ Architecture Technique — `2g2g`

Ce document décrit les choix d'architecture internes, le cycle de vie des données, les registres modulaires, la gestion mémoire et le contrat d'interface WebAssembly de **2g2g** (*Go2Get + Get2Go*).

---

## 1. Principes directeurs

* **Binaire unique sans CGO :** Zéro dépendance C externe afin de garantir une compilation croisée triviale (Linux, macOS, Windows) et une exécution portable en conteneur minimal (*scratch* / *distroless*).
* **Architecture ouverte par registres :** L'ajout d'un format de fichier (`internal/format/`) ou d'une action de pipeline (`internal/engine/action/`) s'effectue par enregistrement isolé (`Register`), sans modifier le cœur de l'orchestrateur.
* **Extensibilité sécurisée (*Sandboxing*) :** Toute logique métier personnalisée ou format propriétaire est exécuté dans une machine virtuelle WebAssembly isolée (`wazero`), sans accès disque ni réseau par défaut.
* **Maîtrise de l'empreinte mémoire :** Surveillance préventive de la RAM avant chaque chargement de fichier et stockage pivot abstrait permettant le débordement sur disque en streaming binaire.

---

## 2. Stack Technique

| Composant | Choix Technique | Justification |
| :--- | :--- | :--- |
| **Langage Hôte** | **Go 1.23+** | Compilation en binaire natif autonome, gestion fine de la mémoire (`runtime/debug`) et concurrence native. |
| **Interface CLI** | `spf13/cobra` *(sans Viper)* | Structuration claire par sous-commandes (`run`, `validate`, `inspect`), gestion des flags et auto-complétion shell. Viper est écarté car le YAML est un plan d'exécution dynamique. |
| **Validation Config** | `santhosh-tekuri/jsonschema/v6` | Validation structurelle stricte via un schéma JSON Draft 2020-12 embarqué dans le binaire (`//go:embed`). |
| **Moteur d'expressions** | `expr-lang/expr` | Compilation en bytecode sécurisée (*sandbox*) pour évaluer des formules de type tableur (`filter`, `compute`) ligne par ligne. |
| **Runtime Wasm** | `wazero` via `extism/go-sdk` | Machine virtuelle WebAssembly 100 % pur Go, isolation mémoire stricte et abstraction automatique des allocations via Extism. |
| **Stockage Disque** | `vmihailenco/msgpack/v5` | Format binaire auto-descriptif supportant le streaming continu (`io.Reader`/`io.Writer`) et le passage efficace vers Wasm. |
| **Templating** | `text/template` + `Masterminds/sprig` | Rendu natif puissant pour générer des rapports ou configurations structurées en sortie. |
| **Fichiers & Globs** | `bmatcuk/doublestar/v4` + `gopkg.in/yaml.v3` | Support des globs récursifs (`**/*.json`) et parsing/sérialisation YAML standard. |

---

## 3. Cycle de vie du flux (`Go2Get` → `Get2Go`)

Le moteur exécute un pipeline linéaire déterministe en 4 phases :

```text
[Sources N fichiers (globs)]
       │
       ▼  1. Go2Get (Extract & Normalize via Format Registry)
[Format Pivot : store.Item / map[string]any]
       │
       ▼  2. Aggregate (append | merge | upsert | .wasm)
[Collection unifiée dans Store (MemoryStore ou TempFileStore)]
       │
       ▼  3. Transform (Pipeline séquentiel via Action Registry)
       │     ├── Niveau Ligne : formules expr (filter, compute)
       │     ├── Niveau Global : actions Go natives (sort, dedup)
       │     └── Niveau Extension : plugins WebAssembly (.wasm via Extism)
       │
       ▼  4. Get2Go (Serialize via Format Registry ou Template)
[Fichier cible unique]
```

### Architecture de transformation à 3 niveaux
1. **Niveau Ligne (`expr`) :** L'expression est compilée *une seule fois* en bytecode au démarrage de l'étape, puis évaluée sur chaque enregistrement `store.Item` en quelques microsecondes.
2. **Niveau Collection (Go natif) :** Opérations nécessitant une vue globale sur l'ensemble des enregistrements (`sort`, `dedup`, `merge`, `upsert`).
3. **Niveau Extension (WebAssembly) :** Délégation vers un module `.wasm` isolé pour les traitements métier complexes ou formats propriétaires.

---

## 4. Architecture modulaire par Registres

Pour éviter tout couplage fort ou `switch` monolithique lors de l'ajout de fonctionnalités, les briques d'entrée/sortie et de transformation reposent sur des registres auto-alimentés via `init()` :

### Registre de Formats (`internal/format/registry.go`)
* Interface **`Codec`** :
  ```go
  type Codec interface {
      Parse(raw []byte) ([]store.Item, error)
      Serialize(items []store.Item) ([]byte, error)
  }
  ```
* Chaque codec (`json.go`, `yaml.go`, `csv.go`, `toml.go`...) enregistre ses extensions au démarrage via `Register(codec, ".yaml", ".yml")`.
* Le helper `normalize.go` unifie automatiquement toute structure racine (objet unique `{...}` ou liste `[{...}]`) vers `[]store.Item`.

### Registre d'Actions (`internal/engine/action/registry.go`)
* Signature universelle **`action.Func`** :
  ```go
  type Func func(ctx context.Context, items []store.Item, params map[string]any) ([]store.Item, error)
  ```
* Chaque action native (`sort.go`, `filter.go`, `compute.go`...) s'enregistre via `action.Register("sort", sortItems)`.
* Toute action se terminant par `.wasm` est automatiquement aiguillée vers `wasm.RunTransform`.

---

## 5. Gestion hybride de la mémoire & Stockage pivot

Pour éviter les dépassements de mémoire (*OOM Killer*) sur des environnements contraints (CI/CD, conteneurs Docker) tout en conservant la vitesse maximale de la RAM :

### Estimation préventive (Facteur 5×)
Avant de charger chaque fichier source de taille disque S, le moteur évalue l'empreinte mémoire estimée :

\[\text{Mémoire estimée} = \text{HeapAlloc} + (S \times 5)\]

* **`HeapAlloc`** : Mémoire actuellement allouée sur le tas Go (`runtime.ReadMemStats`).
* **Facteur `5`** : Marge de sécurité couvrant l'expansion d'un fichier texte (JSON/YAML/CSV) en arbre d'objets dynamiques Go (`map[string]any`).
* **Seuil de bascule :** Fixé à **70 %** du budget alloué (`--max-memory` / `debug.SetMemoryLimit`). Au-delà de ce seuil, le moteur bascule du `MemoryStore` vers le stockage disque `TempFileStore`.

### Passerelle disque MessagePack ↔ JSONL
* **Stockage temporaire (`.msgpack`) :** Les enregistrements sont sérialisés en flux continu au format binaire **MessagePack** dans `os.TempDir()`, offrant une compacité supérieure de 30 à 50 % par rapport au JSON.
* **Inspection & Rejets (`.jsonl`) :** Une passerelle streaming convertit à la volée le flux binaire en **JSON Lines** lisible pour alimenter le fichier de rejets (`dead_letter_file`) ou la commande `2g2g inspect`.

---

## 6. Contrat d'interface WebAssembly (Extism)

Les plugins sont compilés vers WASI (`plugin.wasm`) depuis n'importe quel langage supportant un **PDK Extism** (`go-pdk`, `rust-pdk`, `js-pdk`, `python-pdk`), notamment via le dépôt modèle **`2g2g-template-plugin`**.

* **Compilation TinyGo (Go 1.23+ / TinyGo 0.34+) :**
  ```bash
  tinygo build -o plugin.wasm -target wasip1 -buildmode=c-shared .
  ```
  avec la directive d'exportation `//go:wasmexport transform` (ou `parse`, `aggregate`, `serialize`).
* **Enveloppe JSON d'entrée :**
  ```json
  {
    "data": [
      { "id": 1, "name": "Alice" }
    ],
    "params": {
      "key": "value"
    }
  }
  ```
* **Retour attendu :** La nouvelle collection JSON (`[]store.Item`) sérialisée via le PDK Extism.

---

## 7. Arborescence du projet

```text
2g2g/
├── cmd/
│   ├── root.go                  # Commande racine Cobra (`2g2g`), flags globaux & Version
│   ├── run.go                   # Sous-commande `run` (--dry-run, --max-memory)
│   ├── validate.go              # Sous-commande `validate` (JSON Schema)
│   └── inspect.go               # Sous-commande `inspect` (MessagePack -> JSONL)
├── docs/
│   └── ARCHITECTURE.md
├── internal/
│   ├── config/
│   │   ├── config.go            # Chargement YAML, expansion \${VAR}, validation
│   │   ├── config_test.go
│   │   └── schema.json          # JSON Schema embarqué (//go:embed)
│   ├── store/
│   │   ├── store.go             # Interface Store commune
│   │   ├── memory.go            # Stockage RAM + contrôle préventif 5x
│   │   ├── memory_test.go
│   │   └── tempfile.go          # Stockage disque streaming MessagePack
│   ├── format/
│   │   ├── registry.go          # Interface Codec & registre des formats
│   │   ├── registry_test.go
│   │   ├── normalize.go         # Normalisation objet unique / liste
│   │   ├── normalize_test.go
│   │   ├── json.go              # Codec .json
│   │   ├── json_test.go
│   │   ├── yaml.go              # Codec .yaml / .yml
│   │   └── yaml_test.go
│   ├── wasm/
│   │   ├── runner.go            # Chargement et exécution des plugins via Extism
│   │   └── runner_test.go
│   └── engine/
│       ├── action/
│       │   ├── registry.go      # Registre des actions natives & aiguillage Wasm
│       │   ├── registry_test.go
│       │   ├── sort.go          # Action native `sort`
│       │   └── sort_test.go
│       ├── engine.go            # Orchestrateur principal (Go2Get -> Get2Go)
│       └── engine_test.go
├── examples/
│   ├── plugins/
│   │   └── PLUGIN.md
│   ├── standard/
│   │   └── pipeline.yaml
│   ├── use_plugin/
│   │   └── pipeline.yaml
│   ├── users_1.json
│   └── users_2.yaml
├── main.go
├── go.mod
└── README.md
```
