# Architecture Technique — 2g2g (`Go2Get + Get2Go`)

Ce document détaille les choix d'architecture, la stack technique, le cycle de vie des données et le contrat d'extensibilité WebAssembly de **2g2g**.

---

## 1. Stack Technique

| Composant | Technologie / Bibliothèque | Justification |
| :--- | :--- | :--- |
| **Langage hôte** | **Go** | Binaire statique autonome (`2g2g`), rapide, sans dépendance CGO. |
| **Interface CLI** | **`spf13/cobra`** *(sans Viper)* | Structuration modulaire des sous-commandes (`run`, `validate`, `inspect`), flags et auto-complétion shell. *(Viper est volontairement écarté car les plans d'exécution YAML dynamiques sont gérés directement via `yaml.v3`).* |
| **Runtime Wasm** | **`wazero`** | Runtime WebAssembly 100 % Go, sandbox sécurisée, compilation AOT rapide. |
| **SDK & Mémoire Wasm** | **`Extism`** (`go-sdk` + PDKs) | Construit au-dessus de `wazero` ; abstrait l'allocation mémoire linéaire et fournit des PDK (TinyGo, Rust, JS, Python). |
| **Sérialisation Interne** | **`vmihailenco/msgpack/v5`** | Format binaire compact et rapide pour le `TempFileStore` en flux et les échanges *Zero-Copy* avec Wasm. |
| **Configuration & Validation** | `gopkg.in/yaml.v3` + `santhosh-tekuri/jsonschema` | Parsing YAML avec gestion des nœuds dynamiques (`params`) et validation stricte via JSON Schema embarqué (`//go:embed`). |
| **Globs & Fichiers** | `github.com/bmatcuk/doublestar/v4` | Support des patterns récursifs avancés (`**/*.json`). |
| **Moteur de Templates** | `text/template` + **`Sprig`** | Bibliothèque standard Go enrichie de +100 fonctions utilitaires pour le rendu de `to.template`. |
| **Gestion Mémoire** | `runtime/debug` + `automemlimit` | Pilotage du Garbage Collector (`SetMemoryLimit`) compatible avec les limites *cgroups* (Docker/Kubernetes). |

---

## 2. Structure du Projet Go (`2g2g`)

```text
2g2g/
├── cmd/
│   ├── root.go              # Commande racine Cobra (`2g2g`) et flags globaux
│   ├── run.go               # Sous-commande `2g2g run <config.yaml> [--dry-run] [--max-memory]`
│   ├── validate.go          # Sous-commande `2g2g validate <config.yaml>`
│   └── inspect.go           # Sous-commande `2g2g inspect <file.msgpack>`
├── internal/
│   ├── config/              # Parsing YAML, expansion `${VAR}` et validation JSON Schema
│   ├── store/               # Interface `Store`, `MemoryStore` (moniteur RAM 5x) et `TempFileStore`
│   ├── format/              # Parsers & Serializers natifs (JSON, YAML, CSV, JSONL, MessagePack)
│   ├── wasm/                # Wrapper Extism/`wazero` et gestion des modes Batch / Stream
│   └── engine/              # Orchestrateur du flux (`Go2Get -> Aggregate -> Pipeline -> Get2Go`)
├── main.go                  # Point d'entrée appelant `cmd.Execute()`
└── go.mod
```

---

## 3. Cycle de Vie du Flux (Go2Get → Get2Go)

Pour unifier les modes **1-1** et **N-1**, le moteur manipule un **format pivot dynamique** représentant n'importe quelle structure de données valide (`any` : liste d'objets `[]map[string]any` ou arbre hiérarchique `map[string]any`).

```text
[Sources: from] ──(1. Go2Get: Extract)──▶ [Données normalisées]
                                                   │
                                            (2. Aggregate)
                                                   ▼
[Cible: to.file] ◀──(4. Get2Go: Load)──── [Données transformées] ◀──(3. Transform: to.pipeline)
```

### Étape 1 : Extraction — *Go2Get* (`from`)
* Expansion des variables d'environnement (`os.ExpandEnv`) et résolution des patterns *glob*.
* Parsing individuel de chaque fichier source (formats natifs dont `.json`, `.yaml`, `.csv`, `.jsonl`, `.msgpack`, ou via plugin Wasm).
* Injection optionnelle de métadonnées sources dans chaque enregistrement (ex: `_source_file`).

### Étape 2 : Agrégation (`to.aggregate`)
Rassemble les données extraites des *N* fichiers avant l'entrée dans le pipeline :
* **`append` *(défaut)* :** Concaténation des listes d'enregistrements (`[A] + [B]`).
* **`merge` :** Fusion profonde (*deep merge*) d'objets hiérarchiques (adapté aux fichiers de configuration).
* **`upsert` / `merge_by` :** Fusion des propriétés des objets partageant une clé identique (ex: `id`).
* **Plugin Wasm :** Stratégie personnalisée exportant `aggregate(list_of_parsed_files, params) -> aggregated_data`.

### Étape 3 : Pipeline de Transformation (`to.pipeline`)
* Exécuté **uniquement au niveau de la cible (`to`)** sur l'ensemble des données déjà agrégées.
* Chaîne séquentielle de **0 à N actions** (actions natives comme `sort`, `dedup`, `filter` ou plugins Wasm).
* Les paramètres spécifiques de chaque action (`params`) sont passés de manière agnostique (sérialisés en JSON ou MessagePack) au moteur ou au plugin.

### Étape 4 : Chargement & Rendu — *Get2Go* (`to.file` & `to.template`)
* **Si `--dry-run` est actif :** Aucune écriture disque ; affichage des statistiques d'exécution et d'un aperçu des données sur `stdout`.
* **Si `to.template` est défini :** Exécution du moteur `text/template` + *Sprig* en exposant `.Items`, `.Metadata` et `.Env`, puis écriture du rendu dans `to.file`.
* **Sinon :** Sérialisation vers le format cible (déduit via l'extension de `to.file` ou via plugin Wasm) et écriture atomique sur disque.

---

## 4. Gestion de la Mémoire & Format Pivot sur Disque

Pour éviter tout arrêt brutal par l'OS (*OOM Kill*), notamment dans des environnements CI/CD contraints, le moteur abstrait le stockage intermédiaire derrière une interface `Store` :

### Surveillance et Facteur de Sécurité 5×
1. **Budget RAM :** Calculé au démarrage via `--max-memory` ou détecté automatiquement via `automemlimit` (respectant les quotas conteneurs), appliqué avec `debug.SetMemoryLimit()`.
2. **Estimation préventive :** Avant de charger un fichier source de taille $S$, le moteur lit `runtime.MemStats.HeapAlloc` et applique un **facteur de sécurité de 5×** pour anticiper l'expansion en mémoire d'un arbre parsé :
   $$	ext{Mémoire estimée} = 	ext{HeapAlloc} + (S * 5)$$ où S vaut la taille brute en octets du prochain fichier source à charger (obtenue via os.Stat(file).Size()).

### Bascule `MemoryStore` → `TempFileStore` (Format MessagePack)
* **`MemoryStore` (V1 / Défaut) :** Tant que la mémoire estimée reste sous le seuil (ex: 70 % du budget), les données résident en RAM (`slice`/`map` Go) pour une latence minimale.
* **`TempFileStore` (V2 / Disk-Spilling) :** En cas de dépassement du seuil, les étapes intermédiaires sont écrites en flux continu (*streaming*) sur disque au format binaire **MessagePack (`.msgpack`)** dans un dossier temporaire isolé (`os.MkdirTemp`), garanti nettoyé en fin d'exécution (`defer os.RemoveAll()`, sauf si `--keep-temp` est précisé) :
  * **Compacité & Vitesse :** 30 à 50 % plus léger et 2 à 4× plus rapide à encoder/décoder que le JSON.
  * **Streaming natif :** Les enregistrements sont encodés et lus séquentiellement (`msgpack.NewEncoder` / `msgpack.NewDecoder`) sans charger le fichier entier en RAM.
  * **Passage *Zero-Copy* vers Wasm :** En mode *Row/Chunk*, les octets bruts d'un message MessagePack lus sur disque peuvent être transmis directement au plugin Wasm sans désérialisation intermédiaire en Go.

### Passerelle Streaming MessagePack ↔ JSONL
Afin de concilier performance binaire interne et lisibilité humaine, un convertisseur streaming (`io.Reader` → `io.Writer`, empreinte mémoire constante) assure le pont entre **MessagePack** et **JSON Lines (`.jsonl`)** pour :
* **La commande `2g2g inspect <fichier.msgpack>` :** Permet d'afficher et de filtrer (via `jq`) le contenu d'un fichier temporaire ou d'une archive MessagePack.
* **La *Dead Letter Queue* (`dead_letter_file`) :** Convertit à la volée les enregistrements rejetés en JSONL lisible par un humain.
* **Les entrées/sorties natives :** Support direct des extensions `.msgpack` et `.jsonl` dans `from` et `to.file`.

---

## 5. Politique de Gestion des Erreurs

* **Mode `strict` *(défaut)* :** Toute erreur de parsing, d'agrégation, de plugin ou de rendu interrompt immédiatement le pipeline, déclenche le nettoyage du répertoire temporaire et retourne un code de sortie non-nul (`1`).
* **Mode `tolerant` :** Lorsqu'un fichier secondaire ou un enregistrement échoue, le moteur capture l'erreur, poursuit le traitement sur les données valides et, si `dead_letter_file` est configuré, écrit l'élément rejeté accompagné du motif d'erreur au format `.jsonl`.

---

## 6. Architecture des Plugins Wasm & SDK (`2g2g-plugin-template`)

### Contrat d'interface Wasm (via Extism)
Un module `.wasm` peut implémenter une ou plusieurs des fonctions exportées suivantes. Les échanges s'effectuent via une enveloppe standardisée (JSON ou MessagePack) `{ "data": <any>, "params": <object> }` :

| Rôle | Fonction exportée | Entrée | Sortie |
| :--- | :--- | :--- | :--- |
| **Parser (`from`)** | `parse` | Contenu brut du fichier + `params` | Données pivot |
| **Agrégateur (`aggregate`)** | `aggregate` | Liste des données parsées + `params` | Données agrégées |
| **Action (`pipeline`)** | `transform` | Données courantes + `params` | Données transformées |
| **Serializer (`to`)** | `serialize` | Données finales + `params` | Octets prêts à écrire |

* **Modes d'exécution Wasm :** Support d'un mode *Batch* (jeu de données complet, requis pour le tri ou l'agrégation globale) et d'un mode *Stream/Chunk* (traitement par lots ou ligne par ligne pour limiter l'allocation dans la mémoire linéaire Wasm).

### Dépôt Template (`2g2g-plugin-template`)
Un dépôt GitHub clonable est fourni aux développeurs d'extensions pour masquer la plomberie Extism/WASI :

```text
2g2g-plugin-template/
├── sdk/             # Helpers génériques (ex: sdk.RunTransform[T, P](fn)) gérant la sérialisation (JSON/Msgpack) et les erreurs
├── examples/        # Exemples complets (masquage PII, parser TOML)
├── Taskfile.yml     # Automatisation de la compilation (`tinygo build -target wasi -o plugin.wasm`)
└── README.md        # Guide de démarrage rapide et de test local
```
