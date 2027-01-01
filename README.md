[![CI](https://github.com/ysamu-dev/2g2g/actions/workflows/ci-cd.yml/badge.svg)](https://github.com/ysamu-dev/2g2g/actions/workflows/ci-cd.yml)
![Coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/ysamu-dev/59b8b4e65d9e3fd97ba09ebda7e6f15f/raw/coverage.json&cacheSeconds=300)

# 🚀 2g2g (`2 * g2g` = **Go2Get + Get2Go**)

**2g2g** est un **micro-ETL CLI déclaratif et embarquable**, écrit en **Go**. Il permet d'aller chercher des données (*Go2Get*), de les agréger, filtrer et transformer via un pipeline YAML ou des plugins WebAssembly, puis de les restituer (*Get2Go*) dans le format ou le template de votre choix.

Conçu comme un binaire unique multiplateforme sans dépendance externe (zéro CGO), **2g2g** offre une courbe d'adoption progressive adaptée aussi bien aux **profils Data/Ops ("Excel")** qu'aux **développeurs**.

---

## 📋 Table des matières

* [Pourquoi 2g2g ?](#-pourquoi-2g2g-)
* [Installation](#-installation)
* [Démarrage rapide](#-démarrage-rapide)
* [Référence de configuration (`config.yaml`)](#-référence-de-configuration-configyaml)
* [Utilisation CLI](#-utilisation-cli)
* [Extensibilité WebAssembly (Plugins)](#-extensibilité-webassembly-plugins)
* [Gestion mémoire et performance](#-gestion-mémoire-et-performance)
* [Feuille de route](#%EF%B8%8F-feuille-de-route)
* [Architecture & Contribution](#%EF%B8%8F-architecture--contribution)

---

## 🎯 Pourquoi 2g2g ?

Les pipelines de données modernes imposent souvent de choisir entre des scripts ad-hoc fragiles (Python/Bash) et des plateformes ETL lourdes à déployer. **2g2g** comble ce vide avec une approche en **3 niveaux** :

1. **Profils "Excel" & Ops (YAML + formules `expr`) :**
   Aucun compilateur ni environnement à installer. Fusionnez de multiples fichiers et appliquez des règles familières de type tableur (`score >= 80 && role == "admin"`, `price * 1.2`, `upper(name)`) directement dans votre fichier YAML.
2. **Intégrateurs & DevOps (Templates Go + Sprig) :**
   Transformez vos données agrégées en rapports Markdown, scripts SQL, fichiers HTML ou manifestes de configuration grâce au moteur de templates intégré.
3. **Développeurs (Plugins WebAssembly via Extism) :**
   Ajoutez vos propres formats de fichiers ou algorithmes métier complexes en compilant un module `.wasm` depuis votre langage favori (**Go/TinyGo, Rust, JavaScript/TypeScript, Python, C, Zig...**).

---

## 📦 Installation

### 1. Depuis les binaires précompilés (Recommandé)
Téléchargez le binaire correspondant à votre système d'exploitation et architecture depuis la page **Releases** du dépôt :

| Système d'exploitation | Architecture | Nom du binaire |
| :--- | :--- | :--- |
| **Linux** | x86_64 (`amd64`) | `2g2g-linux-amd64` |
| **Linux** | ARM64 (`arm64`) | `2g2g-linux-arm64` |
| **macOS** | Apple Silicon (`arm64`) | `2g2g-darwin-arm64` |
| **macOS** | Intel (`amd64`) | `2g2g-darwin-amd64` |
| **Windows** | x64 (`amd64`) | `2g2g-windows-amd64.exe` |
| **Windows** | ARM64 (`arm64`) | `2g2g-windows-arm64.exe` |

Renommez le fichier en `2g2g` (ou `2g2g.exe` sous Windows), rendez-le exécutable sous Linux/macOS (`chmod +x 2g2g`), puis placez-le dans un dossier de votre `PATH`.

### 2. Via Go (`go install`)
Si vous disposez d'un environnement Go installé :
```bash
go install github.com/ysamu-dev/2g2g/v2@latest
```

### 3. Compilation depuis les sources
Vous pouvez compiler le projet avec **[Task (go-task)](https://taskfile.dev)** ou directement avec la chaîne Go standard :

```bash
git clone https://github.com/ysamu-dev/2g2g.git
cd 2g2g

# Avec Task (génère dist/2g2g avec la version injectée)
task build

# Ou directement avec Go
go build -o 2g2g .
```

---

## 🚀 Démarrage rapide

### 1. Préparez vos sources et votre `config.yaml`
```yaml
# yaml-language-server: $schema=./internal/config/schema.json
on_error: "strict"

from:
  - "examples/users_*.json"
  - "examples/users_*.yaml"

to:
  file: "examples/output/merged_users.json"
  aggregate: "append"
  pipeline:
    - action: sort
      params:
        field: "name"
        order: "asc"
    - action: "./examples/plugins/mask.wasm"
      params:
        fields: ["email", "role"]
        replacement: "[CONFIDENTIAL]"
```

### 2. Validez et exécutez
```bash
# Vérifie la syntaxe YAML, le schéma JSON et l'existence des plugins
2g2g validate config.yaml

# Simule le résultat dans le terminal sans créer de fichier
2g2g run config.yaml --dry-run -v

# Exécute, réellement, le flux de travail
2g2g run config.yaml
```

---

## 📝 Référence de configuration (`config.yaml`)

Le fichier de configuration supporte l'injection dynamique des variables d'environnement via la syntaxe **`${VAR}`** (ex: `file: "output/report_${ENV}.json"`).

### Formats de fichiers supportés nativement
En entrée (`from`) comme en sortie (`to.file`), **2g2g** détecte automatiquement le codec selon l'extension :
**`.json`** *(streaming)*, **`.jsonl`** / **`.ndjson`** *(streaming)*, **`.yaml`**, **`.yml`**, **`.csv`**, **`.tsv`**, **`.toml`**, **`.xml`**, **`.ini`**.

### Structure générale

| Clé | Obligatoire | Défaut | Description |
| :--- | :--- | :--- | :--- |
| `on_error` | Non | `"strict"` | `"strict"` arrête immédiatement l'exécution à la première erreur ; `"tolerant"` ignore l'élément fautif avec un avertissement. |
| `dead_letter_file` | Non | — | *(v2.2.0)* Chemin d'un fichier `.jsonl` enregistrant les enregistrements rejetés en mode `"tolerant"`. |
| `from` | **Oui** | — | Liste de chemins/patterns *glob* (`["data/*.csv"]`) **ou** objet `{ files: ["data/*.csv"], delimiter: ";" }`. |
| `to.file` | **Oui** | — | Chemin du fichier cible unique généré. |
| `to.delimiter` | Non | `","` | Délimiteur CSV personnalisé en écriture (ex: `";"` ou `"\|"`). |
| `to.aggregate` | Non | `"append"` | Stratégie de fusion des sources : `"append"`, `"merge"`, `"upsert"` ou chemin vers un plugin `.wasm`. |
| `to.template` | Non | — | Chemin vers un fichier template (`.tmpl`) ou chaîne inline Go `text/template` + Sprig pour formater la sortie. |
| `to.pipeline` | Non | `[]` | Liste ordonnée d'étapes de transformation (`action` + `params`). |

### Actions natives du pipeline (`to.pipeline`)

| Action | Paramètres (`params`) | Exemple |
| :--- | :--- | :--- |
| **`coerce`** | `fields` *(map `champ: "int"\|"float"\|"bool"\|"string"`, requis)* | `fields: { age: "int", price: "float" }` |
| **`compute`** | `field` *(requis)*, `expression` *(formule `expr` requise)* | `field: "total_ttc", expression: "price * 1.2"` |
| **`dedup`** | `field` **ou** `fields` *(requis)*, `keep` (`"first"` ou `"last"`) | `field: "email", keep: "last"` |
| **`fill`** | `fields` *(map `champ: valeur_defaut`, requis)* | `fields: { role: "guest", country: "FR" }` |
| **`filter`** | `condition` *(expression booléenne `expr` requise)* | `condition: "age >= 18 && active == true"` |
| **`flatten`** | `separator` (défaut `"."`), `fields` *(optionnel)*, `max_depth` *(optionnel)* | `separator: "_"` |
| **`hash`** | `fields` *(requis)*, `algorithm` (`"sha256"\|"sha512"\|"sha1"`), `salt` | `fields: ["email"], algorithm: "sha256"` |
| **`lookup`** | `from` *(fichier/glob)*, `on` (`"local=externe"`), `as` *(optionnel)* | `from: "clients.csv", on: "client_id=id"` |
| **`mask`** | `fields` *(requis)*, `replacement` (défaut `"***"`), `keep_last` (défaut `0`) | `fields: ["email", "iban"], keep_last: 4` |
| **`omit`** | `fields` *(liste de clés à supprimer, requis)* | `fields: ["_temp_key", "password"]` |
| **`pick`** | `fields` *(liste de clés à conserver, requis)* | `fields: ["id", "email", "total"]` |
| **`rename`** | `mapping` *(map `ancien: nouveau`, requis)* | `mapping: { first_name: "prenom" }` |
| **`sort`** | `field` **ou** `expression` **ou** `by` *(requis)*, `order` (`"asc"` ou `"desc"`) | `by: ["name:asc", "age:desc"]` |
| **`summarize`** | `by` *(optionnel)*, `aggregations` (`count`, `sum`, `avg`, `min`, `max`) | `by: ["dept"], aggregations: { n: "count()" }` |
| **`unwind`** | `field` *(champ tableau requis)*, `as` *(nom cible optionnel)* | `field: "tags", as: "tag"` |
| **`*.wasm`** | Libres *(transmis en JSON au plugin)* | `action: "./plugins/mask.wasm"` |
---

## 💻 Utilisation CLI

```bash
# Afficher l'aide générale ou celle d'une sous-commande
2g2g --help
2g2g run --help

# Afficher la version du binaire
2g2g --version

# Lister les formats, actions natives, exemples YAML et opérateurs expr supportés
2g2g list
2g2g list formats
2g2g list actions
2g2g list expressions

# Afficher la documentation détaillée, tous les paramètres et cas d'usage d'un élément (v1.4.0)
2g2g list actions sort
2g2g list formats toml
2g2g list expressions functions

# Valider un fichier de configuration (silencieux si valide, exit 0)
2g2g validate config.yaml

# Exécuter un flux de travail (simulation, limite d'items, mémoire en Mo, template personnalisé)
2g2g run config.yaml --dry-run --limit 5
2g2g run config.yaml --max-memory 256 --verbose
2g2g run config.yaml --to-template "templates/report.md.tmpl"
2g2g run config.yaml --dry-run --to-template '- {{ .name | upper }}'

# Inspecter un fichier temporaire binaire MessagePack en JSONL lisible (v2.1.0)
2g2g inspect /tmp/2g2g/step_1.msgpack

# Installer l'auto-complétion shell (bash, zsh, fish, powershell)
2g2g completion zsh > "${fpath}/_2g2g"
```

### Templating de sortie (`to.template` / `--to-template`)

**2g2g** intègre le moteur **`text/template`** enrichi des fonctions **[Sprig](https://github.com/Masterminds/sprig)** (`toJson`, `upper`, `title`, `round`, `default`, `now`, `date`, etc., avec blocage de `env` et `expandenv` par sécurité) :

* **Mode simplifié par élément (sans boucle) :** Si le template ne contient pas `{{ range`, il est appliqué automatiquement à chaque élément (`- **{{ .full_name }}** ({{ .email }})`). Si `to.file` se termine par `.json`, `2g2g` assemble automatiquement les fragments en un tableau JSON valide.
* **Mode global (`{{ range . }}`) :** Permet de structurer l'intégralité du document (en-têtes, compteurs `{{ len . }}`, tableaux Markdown ou objet JSON racine).

### Intégration CRON, Scripts & Codes de sortie

**2g2g** est conçu pour s'intégrer nativement dans des tâches **CRON**, des pipelines **CI/CD** ou des chaînes de commandes Unix (`|`, `&&`, `set -e`) :

* **Silence par défaut :** En cas de succès sans `--verbose`, aucune sortie n'est émise afin de garder vos journaux CRON propres.
* **Séparation stricte `stdout` / `stderr` :**
  * **`stdout` :** Reçoit **uniquement** les données produites (résultat sérialisé en `--dry-run`, flux JSONL de `inspect`, `--version`). Vous pouvez chaîner directement la sortie vers d'autres outils même avec `-v` (ex: `2g2g run config.yaml --dry-run -v | jq .`).
  * **`stderr` :** Reçoit tous les messages de diagnostic (`--verbose`), les avertissements en mode tolerant (`[WARN]`) et les erreurs fatales.

| Code de sortie | Signification | Cas déclencheurs |
| :--- | :--- | :--- |
| **`0`** | **Succès** | Le flux de travail ou la validation s'est terminé sans erreur fatale. |
| **`1`** | **Erreur d'exécution** | Échec de lecture/écriture disque, dépassement mémoire, erreur de parsing en mode `strict` ou erreur dans un plugin Wasm. |
| **`2`** | **Erreur de configuration / CLI** | Argument manquant, drapeau inconnu, fichier YAML introuvable ou non conforme au schéma JSON. |

#### Exemple de tâche CRON
```cron
# Exécute le flux de travail chaque heure : silence total si OK, alerte mail uniquement si stderr ou exit != 0
0 * * * * /usr/local/bin/2g2g run /etc/2g2g/config.yaml
```

---

## 🧩 Extensibilité WebAssembly (Plugins)

**2g2g** embarque un runtime WebAssembly pur Go (**`wazero` + `Extism`**). Tout chemin se terminant par `.wasm` dans `to.pipeline` (ou `to.aggregate`) est chargé dans un environnement isolé (*sandbox*) sans accès au réseau ni au système de fichiers hôte.

### Créer un plugin en quelques minutes
Utilisez le dépôt modèle officiel **[2g2g-template-plugin](https://github.com/ysamu-dev/2g2g-template-plugin)** qui fournit la structure prête à compiler (Go/TinyGo, Rust, JS/TS, Python) et un `Taskfile.yml` multi-OS.

### Contrat d'interface JSON
Chaque plugin reçoit un objet JSON sur son entrée standard Extism et renvoie la liste transformée :
```json
{
  "data": [
    { "id": 1, "name": "Alice", "email": "alice@example.com" }
  ],
  "params": {
    "fields": ["email"],
    "replacement": "***"
  }
}
```

---

## ⚡ Gestion mémoire et performance

Conçu pour traiter aussi bien quelques kilo-octets que des millions d'enregistrements sous contrainte mémoire stricte :

* **Streaming `O(1)` de bout en bout :** Les codecs **`.json`** et **`.jsonl` / `.ndjson`** (propulsés par `goccy/go-json`) décodent et sérialisent les enregistrements au fil de l'eau (`ParseStream` / `SerializeStream`) sans matérialiser le fichier complet en mémoire. Les actions unitaires consécutives (`filter`, `compute`, `mask`, `hash`, `pick`, `omit`, `rename`, `fill`, `coerce`, `flatten`, `unwind`) sont fusionnées dès l'ingestion pour un flux continu à empreinte RAM constante (`0 Mo` d'espace disque temporaire requis) et arrêt anticipé dès que `--limit` est atteint.
* **Pilotage mémoire & Stockage hybride (`HybridStore`) :** Le runtime Go est borné via `debug.SetMemoryLimit` et surveillé sans pause bloquante (`runtime/metrics`). Pour les opérations globales (comme `sort` ou `dedup`), le traitement démarre en RAM (`MemoryStore`) et bascule automatiquement sur disque en streaming binaire **MessagePack** (`TempFileStore`) au-delà de **70 %** du budget `--max-memory` (256 Mo par défaut), avec nettoyage garanti en fin d'exécution.
* **Tri externe par fusion K-Way (`sort`) :** Les clés de tri sont pré-calculées en `O(N)` et triées sans réflexion (`slices.SortStableFunc`). Lorsque le volume dépasse le budget mémoire, `sort` partitionne les données en runs triés sur disque (`.msgpack`) puis les fusionne en streaming via un tas binaire (`container/heap`).

### 📊 Rapport de performance (`v1.x` → `v2.0.0`)

Voir le [rapport](https://github.com/ysamu-dev/2g2g/benchmarks/reports/report.html)

---

## 🗺️ Feuille de route

* [x] **Socle Core (`v1.0.0`) :** CLI Cobra (`run`, `validate`, `completion`, `--version`), codecs JSON & YAML par registre, validation JSON Schema embarquée, moniteur RAM 5×, action `sort` par registre et exécution de plugins WebAssembly via Extism.
* [x] **Expressions & Nouveaux Formats (`v1.1.0`) :** Intégration de `expr-lang/expr` (`filter`, `compute`, `sort` dynamique), action `dedup`, commande `2g2g list` et support natif CSV, TOML, XML et JSONL.
* [x] **Templating de sortie (`v1.2.0`) :** Rendu personnalisé via fichier ou chaîne inline (`to.template` et `--to-template`), option `--limit`, syntaxe simplifiée par élément (`text/template` + fonctions Sprig sécurisées) et support global `{{ range . }}`.
* [x] **Actions natives avancées & Formats étendus (`v1.3.0`) :** Boîte à outils déclarative étendue incluant le tri multi-colonnes (`sort` avec `by`), la manipulation de schéma (`pick`, `omit`, `rename`, `fill`), l'enrichissement croisé (`lookup`), la confidentialité RGPD (`mask`, `hash`), le typage et la restructuration (`coerce`, `flatten`, `unwind`), l'agrégation (`summarize`), les délimiteurs CSV personnalisés (`from.delimiter` / `to.delimiter`) et le support natif `.tsv` et `.ini`.
* [x] **Documentation CLI interactive (`v1.4.0`) :** Enrichissement de `2g2g list` avec inspection détaillée à 2 niveaux (`2g2g list actions <nom>`, `2g2g list formats <ext>`, `2g2g list expressions <sujet>`), tableaux de paramètres, cas d'usage multiples et auto-complétion shell dynamique.
* [x] **Scalabilité Disque, Streaming `O(1)` & Benchmarks (`v2.0.0`) :** Streaming bout-en-bout (`ParseStream` / `SerializeStream` sur `.json` et `.jsonl` via `goccy/go-json`), fusion des actions unitaires (`RowFunc`) dès l'ingestion, stockage hybride `HybridStore` (**MessagePack**) sans pause STW (`runtime/metrics` + `debug.SetMemoryLimit`), tri externe par fusion K-Way optimisé (`slices.SortStableFunc`) et harnais de benchmarks multi-releases avec rapport HTML.
* [ ] **Streaming étendu & Observabilité (`v2.1.0`) :** Support du streaming `O(1)` (`StreamParser` / `StreamSerializer`) pour les formats tabulaires et volumineux **`.csv`**, **`.tsv`** (y compris avec délimiteur personnalisé) et **`.xml`**, commande `2g2g inspect <fichier.msgpack>` pour décoder en streaming les fichiers temporaires vers du JSONL lisible et option `--keep-temp` sur `run`.
* [ ] **Support Excel `.xlsx` & Résilience (`v2.2.0`) :** Codec natif **`.xlsx`** (lecture en streaming et export vers `.csv`/`.json`/`.jsonl`, ainsi que génération de classeurs Excel en sortie) via pilote 100 % pur Go, et support de `dead_letter_file` pour enregistrer en streaming `.jsonl` les enregistrements et fichiers en échec en mode `on_error: "tolerant"`.
* [ ] **Agrégations avancées (`v2.3.0`) :** Stratégies de fusion `merge` et `upsert` sur `to.aggregate` compatibles avec le stockage hybride mémoire/disque.
* [ ] **DRAFT - Connecteurs Bases de Données SQL (`v3.0.0`) :** Extraction par requêtes (`SELECT`) dans `from` et chargement (`insert`, `upsert`, `replace`) dans `to` via des pilotes 100 % pur Go sans CGO (**PostgreSQL**, **MySQL/MariaDB**, **SQLite**).

---

## 🏗️ Architecture & Contribution

Les détails d'implémentation interne (registres de codecs et d'actions, cycle de vie *Go2Get → Get2Go*, contrat Wasm) sont documentés dans **[ARCHITECTURE.md](docs/ARCHITECTURE.md)**.

Les contributions sont les bienvenues ! Pour ajouter un format ou une action native :
1. Implémentez le codec dans `internal/format/` ou l'action dans `internal/engine/action/` via leur fonction `Register(...)`.
2. Ajoutez les tests unitaires associés (`go test -v ./...`).
3. Ouvrez une *Pull Request*.

---

## 📄 Licence

Distribué sous licence **MIT** — libre d'utilisation, d'audit et d'amélioration.
Créé par [@ysamu-dev](https://github.com/ysamu-dev).
