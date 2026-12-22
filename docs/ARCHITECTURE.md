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
| **Langage Hôte** | **Go 1.26.5+** | Compilation en binaire natif autonome, gestion fine de la mémoire (`runtime/debug`) et concurrence native. |
| **Interface CLI** | `spf13/cobra` *(sans Viper)* | Structuration claire par sous-commandes (`run`, `validate`, `list`, `completion`), documentation interactive multi-niveaux (`list <catégorie> <élément>`), gestion des flags et auto-complétion shell dynamique. Viper est écarté car le YAML est un plan d'exécution dynamique. |
| **Validation Config** | `santhosh-tekuri/jsonschema/v6` | Validation structurelle stricte via un schéma JSON Draft 2020-12 embarqué dans le binaire (`//go:embed`). |
| **Moteur d'expressions** | `expr-lang/expr` | Compilation en bytecode sécurisée (*sandbox*) pour évaluer des formules de type tableur (`filter`, `compute`, `sort` dynamique) ligne par ligne. |
| **Runtime Wasm** | `wazero` via `extism/go-sdk` | Machine virtuelle WebAssembly 100 % pur Go, isolation mémoire stricte et abstraction automatique des allocations via Extism. |
| **Templating** | `text/template` + `Masterminds/sprig/v3` | Rendu natif personnalisé (fichier ou inline) avec helpers Sprig sécurisés (fonctions `env` et `expandenv` désactivées). |
| **Formats & Globs** | `bmatcuk/doublestar/v4`, `gopkg.in/yaml.v3`, `pelletier/go-toml/v2` + stdlib | Support des globs récursifs (`**/*.json`) et parsing/sérialisation natifs (JSON, YAML, CSV, TOML, XML, JSONL). |
| **Stockage Disque** *(v2.0.0)* | `vmihailenco/msgpack/v5` | Format binaire auto-descriptif supportant le streaming continu (`io.Reader`/`io.Writer`) pour le débordement disque et la commande `inspect`. |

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
       ▼  3. Transform (Pipeline séquentiel via Action Registry + --limit)
       │     ├── Niveau Ligne : formules expr (filter, compute, sort dynamique) & conversions (coerce, mask, hash, flatten, fill, pick, omit, rename)
       │     ├── Niveau Global : actions Go natives (sort, dedup, lookup, unwind, summarize)
       │     └── Niveau Extension : plugins WebAssembly (.wasm via Extism)
       │
       ▼  4. Get2Go (Rendu Template ou Sérialisation via Format Registry)
[Fichier cible unique (ou stdout en --dry-run)]
```

### Architecture de transformation à 3 niveaux
1. **Niveau Ligne (`expr` & transformations unitaires) :** Les expressions `expr` sont compilées *une seule fois* en bytecode au démarrage de l'étape, puis évaluées sur chaque enregistrement `store.Item` (`filter`, `compute`, `sort` via `expression`), au même titre que les transformations unitaires de schéma, typage et confidentialité (`pick`, `omit`, `rename`, `fill`, `coerce`, `mask`, `hash`, `flatten`).
2. **Niveau Collection (Go natif) :** Opérations nécessitant une vue globale ou modifiant la cardinalité des enregistrements (`sort` simple ou multi-colonnes `by`, `dedup`, `lookup`, `unwind`, `summarize`), suivies le cas échéant par la troncature `--limit`.
3. **Niveau Extension (WebAssembly) :** Délégation vers un module `.wasm` isolé pour les traitements métier complexes ou formats propriétaires.

### Moteur de templating de sortie (`internal/template/`)
Lorsqu'un template est défini via `to.template` ou `--to-template` (chemin de fichier ou chaîne inline contenant `{{ ... }}`), `2g2g` propose deux modes de rendu :
1. **Mode simplifié par élément (sans `{{ range`) :** Le template est appliqué automatiquement à chaque `store.Item` (`{{ .full_name }}`). Si la cible (`to.file`) porte l'extension `.json`, les fragments rendus sont automatiquement assemblés et validés sous forme de tableau JSON (`[...]`).
2. **Mode global (`{{ range . }}`) :** Le template reçoit la collection complète `[]store.Item` afin de contrôler l'en-tête, le pied de page ou la structure racine du document généré.

---

## 4. Architecture modulaire par Registres

Pour éviter tout couplage fort ou `switch` monolithique lors de l'ajout de fonctionnalités, les briques d'entrée/sortie et de transformation reposent sur des registres auto-alimentés via `init()` et exposés dynamiquement à la CLI (`2g2g list`) :

### Registre de Formats (`internal/format/registry.go`)
* Interface **`Codec`** :
  ```go
  type Codec interface {
      Parse(raw []byte) ([]store.Item, error)
      Serialize(items []store.Item) ([]byte, error)
  }
  ```
* Chaque codec (`json.go`, `yaml.go`, `jsonl.go`, `csv.go` pour `.csv`/`.tsv` via `DelimitedCodec`, `toml.go`, `xml.go`, `ini.go`) enregistre ses extensions au démarrage via `Register(...)`.
* Le helper `normalize.go` unifie automatiquement toute structure racine (objet unique `{...}` ou liste `[{...}]`) vers `[]store.Item`.

### Registre d'Actions (`internal/engine/action/registry.go`)
* Signature universelle **`action.Func`** :
  ```go
  type Func func(ctx context.Context, items []store.Item, params map[string]any) ([]store.Item, error)
  ```
* Chaque action native (`coerce`, `compute`, `dedup`, `fill`, `filter`, `flatten`, `hash`, `lookup`, `mask`, `omit`, `pick`, `rename`, `sort`, `summarize`, `unwind`) s'enregistre au démarrage via `action.Register(...)`.
* Toute action se terminant par `.wasm` est automatiquement aiguillée vers `wasm.RunTransform`.

---

## 5. Gestion hybride de la mémoire & Stockage pivot

Pour éviter les dépassements de mémoire (*OOM Killer*) sur des environnements contraints (CI/CD, conteneurs Docker) tout en conservant la vitesse maximale de la RAM :

### Estimation préventive (Facteur 5×)
Avant de charger chaque fichier source de taille disque S, le moteur évalue l'empreinte mémoire estimée :

\[\text{Mémoire estimée} = \text{HeapAlloc} + (S \times 5)\]

* **`HeapAlloc`** : Mémoire actuellement allouée sur le tas Go (`runtime.ReadMemStats`).
* **Facteur `5`** : Marge de sécurité couvrant l'expansion d'un fichier texte (JSON/YAML/CSV) en arbre d'objets dynamiques Go (`map[string]any`).
* **Seuil de bascule :** Fixé à **70 %** du budget alloué (`--max-memory` / `debug.SetMemoryLimit`). Au-delà de ce seuil, le moteur bascule du `MemoryStore` vers le stockage disque `TempFileStore` *(v2.0.0)*.

### Passerelle disque MessagePack ↔ JSONL *(v2.0.0)*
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
├── .github/					 # Workflows Github (CI/CD, Coverage et Release)
├── cmd/
│   ├── list.go                  # Sous-commande `list` (routage 0/1/2 niveaux & complétion dynamique)
│   ├── list_actions.go          # Documentation détaillée, paramètres & exemples des actions natives/Wasm
│   ├── list_actions_test.go
│   ├── list_expressions.go      # Documentation détaillée de la syntaxe expr (operators, functions, examples)
│   ├── list_expressions_test.go
│   ├── list_formats.go          # Documentation détaillée des codecs & options de formats
│   ├── list_formats_test.go
│   ├── list_test.go
│   ├── root.go                  # Commande racine Cobra (`2g2g`), flags globaux & Version
│   ├── root_test.go
│   ├── run.go                   # Sous-commande `run` (--dry-run, --max-memory, --limit, --to-template)
│   ├── run_test.go
│   ├── validate.go              # Sous-commande `validate` (JSON Schema & sémantique)
│   └── validate_test.go
├── docs/
│   └── ARCHITECTURE.md
├── examples/                    # Exemples de pipelines YAML et plugins
│   ├── full/
│   ├── plugins/
│   │   └── PLUGIN.md
│   ├── sort/
│   ├── standard/
│   ├── template/
│   └── use_plugin/
├── internal/
│   ├── config/
│   │   ├── config.go            # Chargement YAML, expansion ${VAR}, validation sémantique
│   │   ├── config_test.go
│   │   └── schema.json          # JSON Schema embarqué (//go:embed)
│   ├── engine/
│   │   ├── action/
│   │   │   ├── coerce.go        # Action native coerce (int, float, bool, string)
│   │   │   ├── coerce_test.go
│   │   │   ├── compute.go       # Action native compute (formule expr)
│   │   │   ├── compute_test.go
│   │   │   ├── dedup.go         # Action native dedup (clé simple ou composite)
│   │   │   ├── dedup_test.go
│   │   │   ├── fill.go          # Action native fill (valeurs par défaut)
│   │   │   ├── fill_test.go
│   │   │   ├── filter.go        # Action native filter (condition expr)
│   │   │   ├── filter_test.go
│   │   │   ├── flatten.go       # Action native flatten (aplatissement d'objets imbriqués)
│   │   │   ├── flatten_test.go
│   │   │   ├── hash.go          # Action native hash (sha256, sha512, sha1 + salt)
│   │   │   ├── hash_test.go
│   │   │   ├── lookup.go        # Action native lookup (jointure fichier externe)
│   │   │   ├── lookup_test.go
│   │   │   ├── mask.go          # Action native mask (masquage RGPD)
│   │   │   ├── mask_test.go
│   │   │   ├── omit.go          # Action native omit (exclusion de champs)
│   │   │   ├── omit_test.go
│   │   │   ├── pick.go          # Action native pick (sélection de champs)
│   │   │   ├── pick_test.go
│   │   │   ├── registry.go      # Registre des actions natives & aiguillage Wasm
│   │   │   ├── registry_test.go
│   │   │   ├── rename.go        # Action native rename (renommage de clés)
│   │   │   ├── rename_test.go
│   │   │   ├── sort.go          # Action native sort (champ, expression expr ou multi-colonnes by)
│   │   │   ├── sort_test.go
│   │   │   ├── summarize.go     # Action native summarize (group-by + count, sum, avg, min, max)
│   │   │   ├── summarize_test.go
│   │   │   ├── unwind.go        # Action native unwind (dépliage de tableaux)
│   │   │   └── unwind_test.go
│   │   ├── engine.go            # Orchestrateur principal (Go2Get -> Get2Go)
│   │   └── engine_test.go
│   ├── format/
│   │   ├── csv.go               # Codecs .csv (délimiteur configurable) et .tsv
│   │   ├── csv_test.go
│   │   ├── ini.go               # Codec .ini (sections & clés globales)
│   │   ├── ini_test.go
│   │   ├── json.go              # Codec .json
│   │   ├── json_test.go
│   │   ├── jsonl.go             # Codec .jsonl / .ndjson
│   │   ├── jsonl_test.go
│   │   ├── normalize.go         # Normalisation objet unique / liste
│   │   ├── normalize_test.go
│   │   ├── registry.go          # Interface Codec, DelimitedCodec & registre des formats
│   │   ├── registry_test.go
│   │   ├── toml.go              # Codec .toml
│   │   ├── toml_test.go
│   │   ├── tsv_test.go
│   │   ├── xml.go               # Codec .xml
│   │   ├── xml_test.go
│   │   ├── yaml.go              # Codec .yaml / .yml
│   │   └── yaml_test.go
│   ├── store/
│   │   ├── memory.go            # Stockage RAM + contrôle préventif 5x
│   │   └── memory_test.go
│   ├── template/
│   │   ├── render.go            # Moteur text/template + Sprig sécurisé (élément / global)
│   │   └── render_test.go
│   └── wasm/
│       ├── runner.go            # Chargement et exécution des plugins via Extism
│       └── runner_test.go
├── go.mod
├── main.go
├── main_test.go
├── README.md
└── Taskfile.yml
```
