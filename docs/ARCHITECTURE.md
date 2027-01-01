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
| **Moteur d'expressions** | `expr-lang/expr` | Compilation unique en bytecode sécurisé (*sandbox*) avant le flux pour évaluer des formules de type tableur (`filter`, `compute`, `sort` dynamique) en `O(1)`. |
| **Runtime Wasm** | `wazero` via `extism/go-sdk` | Machine virtuelle WebAssembly 100 % pur Go, isolation mémoire stricte et abstraction automatique des allocations via Extism. |
| **Templating** | `text/template` + `Masterminds/sprig/v3` | Rendu natif personnalisé (fichier ou inline) avec helpers Sprig sécurisés (fonctions `env` et `expandenv` désactivées). |
| **Formats & Globs** | `goccy/go-json`, `bmatcuk/doublestar/v4`, `gopkg.in/yaml.v3`, `pelletier/go-toml/v2` + stdlib | Support des globs récursifs (`**/*.json`), streaming haute vitesse JSON/JSONL (`goccy/go-json`) et parsing/sérialisation natifs (YAML, CSV, TSV, TOML, XML, INI). |
| **Stockage Disque** | `vmihailenco/msgpack/v5` | Format binaire auto-descriptif en streaming continu (`bufio` 64 Ko + `io.ReadWriteSeeker`) utilisé par `TempFileStore`, `HybridStore` et les runs du tri externe K-Way. |

---

## 3. Cycle de vie du flux (`Go2Get` → `Get2Go`)

Le moteur exécute un pipeline linéaire déterministe en 4 phases :

```text
[Sources N fichiers (globs)]
       │
       ├──► Voie rapide Streaming O(1) bout-en-bout (si pipeline vide ou 100% RowFunc + sortie streamable)
       │    [StreamParser] ──► [RowFuncs fusionnées] ──► [StreamSerializer] ──► [Fichier cible (0 Mo disque temp.)]
       │
       └──► Voie hybride avec étapes globales (sort, dedup, summarize, lookup, .wasm, templates...)
              │
              ▼  1. Go2Get + Bloc RowFunc initial fusionné (Ingestion sans store intermédiaire)
              │  [ParseStream / Parse] ──► [RowFuncs] ──► [HybridStore (MemoryStore <-> TempFileStore .msgpack)]
              │
              ▼  2. Transform (Étapes globales & post-globales)
              │     ├── Streaming Store-to-Store (StreamFunc) : tri externe K-Way (sort) + --limit anticipé
              │     ├── Bloc Streaming O(1) (RowFunc) : étapes unitaires post-globales fusionnées par lots de 512
              │     └── Niveau Collection / Extension : dedup, summarize, lookup et plugins .wasm
              │
              ▼  3. Get2Go (StreamSerializer direct ou Rendu Template / Sérialisation standard)
       [Fichier cible unique (ou stdout en --dry-run)]
```

### Architecture d'exécution à 3 niveaux
1. **Voie rapide Streaming `O(1)` bout-en-bout (`runDirectOutputStream`) :** Lorsque le pipeline ne contient que des actions unitaires (`RowFunc`) ou est vide (`pipeline: []`), et que le format de sortie supporte l'écriture en flux (`.json`, `.jsonl`, `.ndjson`), les enregistrements sont lus, transformés et écrits au fil de l'eau dans un `bufio.Writer` de 256 Ko sans jamais passer par un `HybridStore`.
2. **Ingestion fusionnée + Tri externe K-Way (`ingestFilesIntoStore` & `StreamFunc`) :** Lorsqu'une étape globale est présente, le premier bloc d'actions unitaires (`compileLeadingRowBlock`) est exécuté directement pendant la lecture des fichiers afin d'éviter un `HybridStore` intermédiaire. L'action `sort` opère ensuite de `src store.Store` vers `dst store.Store` : en mémoire si le budget le permet, sinon par **External K-Way Merge Sort**.
3. **Niveau Collection & Extension (`Func` & `.wasm`) :** Opérations nécessitant une vue globale (`dedup`, `summarize`, `lookup`) et délégation vers les modules WebAssembly isolés (`.wasm`).

### Moteur de templating de sortie (`internal/template/`)
Lorsqu'un template est défini via `to.template` ou `--to-template` (chemin de fichier ou chaîne inline contenant `{{ ... }}`), `2g2g` propose deux modes de rendu :
1. **Mode simplifié par élément (sans `{{ range`) :** Le template est appliqué automatiquement à chaque `store.Item` (`{{ .full_name }}`). Si la cible (`to.file`) porte l'extension `.json`, les fragments rendus sont automatiquement assemblés et validés sous forme de tableau JSON (`[...]`).
2. **Mode global (`{{ range . }}`) :** Le template reçoit la collection complète `[]store.Item` afin de contrôler l'en-tête, le pied de page ou la structure racine du document généré.

---

## 4. Architecture modulaire par Registres

Pour éviter tout couplage fort ou `switch` monolithique lors de l'ajout de fonctionnalités, les briques d'entrée/sortie et de transformation reposent sur des registres auto-alimentés via `init()` et exposés dynamiquement à la CLI (`2g2g list`) :

### Registre de Formats (`internal/format/registry.go`)
* Interface de base **`Codec`** :
  ```go
  type Codec interface {
      Parse(raw []byte) ([]store.Item, error)
      Serialize(items []store.Item) ([]byte, error)
  }
  ```
* **Interfaces optionnelles de streaming `O(1)`** (implémentées par `.json`, `.jsonl` et `.ndjson` via `goccy/go-json`) :
  ```go
  type StreamParser interface {
      ParseStream(r io.Reader, emit func(store.Item) error) error
  }

  type StreamSerializer interface {
      SerializeStream(w io.Writer, each func(func(store.Item) error) error) error
  }
  ```
* Chaque codec (`json.go`, `yaml.go`, `jsonl.go`, `csv.go` pour `.csv`/`.tsv` via `DelimitedCodec`, `toml.go`, `xml.go`, `ini.go`) enregistre ses extensions au démarrage via `Register(...)`.
* Le helper `normalize.go` unifie automatiquement toute structure racine (objet unique `{...}` ou liste `[{...}]`) vers `[]store.Item`.

### Registre d'Actions (`internal/engine/action/registry.go`)
Trois niveaux d'enregistrement permettent de concilier simplicité d'écriture et exécution en streaming :
* **`action.RegisterRow(name, RowCompiler)` :** Enregistre une action unitaire streaming (`RowFunc`) et génère automatiquement son wrapper batch pour `Execute(...)` :
  ```go
  type RowFunc func(ctx context.Context, item store.Item) ([]store.Item, error)
  type RowCompiler func(params map[string]any) (RowFunc, error)
  ```
* **`action.RegisterStream(name, StreamFunc, Func)` :** Enregistre une action capable de transformer directement un `store.Store` vers un autre en streaming borné en mémoire (utilisé par `sort`).
* **`action.Register(name, Func)` :** Enregistre une action globale opérant sur une collection complète (`dedup`, `summarize`, `lookup`).
* Toute action se terminant par `.wasm` est automatiquement aiguillée vers `wasm.RunTransform`.

---

## 5. Gestion hybride de la mémoire & Stockage pivot

Pour éviter les dépassements de mémoire (*OOM Killer*) sur des environnements contraints (CI/CD, conteneurs Docker) tout en conservant la vitesse maximale de la RAM :

### Pilotage GC (`debug.SetMemoryLimit`) & Surveillance sans pause STW
* Au démarrage de `engine.Run`, le runtime Go reçoit une limite mémoire souple via `debug.SetMemoryLimit` (avec un plancher minimal de 24 Mo couvrant le binaire de base), incitant le Garbage Collector à recycler et restituer agressivement les pages libres à l'OS avant d'allouer davantage.
* Contrairement à `runtime.ReadMemStats` (qui déclenche une pause *Stop-The-World*), `MemoryStore` lit la métrique `/memory/classes/heap/objects:bytes` via **`runtime/metrics`** en temps constant sans bloquer les goroutines.

### Estimation préventive et bascule `HybridStore` (Facteur 5×)
Pour les formats non streamables (de taille `S`) et les lots en cours de traitement, `HybridStore` évalue l'empreinte mémoire :

\[\text{Mémoire estimée} = \text{HeapObjects} + (S \times 5)\]

* **Seuil à 70 % :** Dès que le budget `--max-memory` dépasse 70 %, `HybridStore` migre les items déjà en `MemoryStore` vers un `TempFileStore` (`.msgpack` dans `os.TempDir()`), libère la RAM et poursuit en streaming disque jusqu'au `Close()` automatique.

### Tri externe par fusion K-Way (`internal/engine/action/sort.go`)
1. **Pré-calcul des clés (`Schwartzian transform`) & Tri générique :** Les expressions `expr` ou chemins de tri sont évalués une seule fois par enregistrement (`O(N)`) avant le tri, et les lots sont triés via `slices.SortStableFunc` (zéro réflexion).
2. **Partitionnement & Fusion K-Way :** Si le volume reste sous 50 % du budget `--max-memory`, le tri s'effectue intégralement en RAM (`0 Mo` disque). Au-delà, le flux est découpé en runs triés sur disque (`2g2g-sort-run-*.msgpack`), puis fusionné en streaming via une file de priorité (`container/heap`) avec arrêt immédiat dès que `--limit` est atteint.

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
├── benchmarks/                  # Matrice de benchmarks cross-releases & mesure RSS / Disque / CPU
│   ├── releases/                # Vide, mais doit contenir les exécutables de 2g2g pour lancer les benchmarks
│   ├── reports/
│   │   ├── BENCHMARKS.md
│   │   └── report.html
│   ├── results/                 # Contient les résultats bruts au format .txt
│   ├── release_test.go
│   ├── rusage_unix.go
│   ├── rusage_unix_test.go
│   ├── rusage_windows.go
│   └── rusage_windows_test.go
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
│   ├── lookup/
│   ├── plugins/
│   │   └── PLUGIN.md
│   ├── sort/
│   ├── standard/
│   ├── streaming/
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
│   │   ├── engine.go            # Orchestrateur principal (Go2Get -> Get2Go, streaming direct & hybride)
│   │   ├── engine_bench_test.go
│   │   └── engine_test.go
│   ├── format/
│   │   ├── csv.go               # Codecs .csv (délimiteur configurable) et .tsv
│   │   ├── csv_test.go
│   │   ├── ini.go               # Codec .ini (sections & clés globales)
│   │   ├── ini_test.go
│   │   ├── json.go              # Codec .json (standard & streaming O(1) via goccy/go-json)
│   │   ├── json_test.go
│   │   ├── jsonl.go             # Codec .jsonl / .ndjson (standard & streaming O(1) via goccy/go-json)
│   │   ├── jsonl_test.go
│   │   ├── normalize.go         # Normalisation objet unique / liste
│   │   ├── normalize_test.go
│   │   ├── registry.go          # Interfaces Codec, DelimitedCodec, StreamParser, StreamSerializer
│   │   ├── registry_test.go
│   │   ├── toml.go              # Codec .toml
│   │   ├── toml_test.go
│   │   ├── tsv_test.go
│   │   ├── xml.go               # Codec .xml
│   │   ├── xml_test.go
│   │   ├── yaml.go              # Codec .yaml / .yml
│   │   └── yaml_test.go
│   ├── store/
│   │   ├── hybrid.go            # Orchestrateur hybride RAM -> Disque au seuil de 70 %
│   │   ├── hybrid_test.go
│   │   ├── memory.go            # Stockage RAM + mesure sans STW (runtime/metrics)
│   │   ├── memory_test.go
│   │   ├── store.go             # Types pivot (Item) & interface streaming Store
│   │   ├── store_bench_test.go
│   │   ├── tempfile.go          # Stockage disque en streaming binaire MessagePack
│   │   └── tempfile_test.go
│   ├── template/
│   │   ├── render.go            # Moteur text/template + Sprig sécurisé (élément / global)
│   │   └── render_test.go
│   └── wasm/
│       ├── runner.go            # Chargement et exécution des plugins via Extism
│       └── runner_test.go
├── scripts/
│   └── benchmd/                 # Générateur de rapports Markdown & HTML interactifs pour benchmarks
│       ├── main.go
│       └── main_test.go
├── go.mod
├── main.go
├── main_test.go
├── README.md
└── Taskfile.yml
```
