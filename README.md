# 2g2g (`2 * g2g` = Go2Get + Get2Go)

**2g2g** est un micro-ETL CLI développé en Go permettant d'aller chercher des données (**Go2Get**), de les agréger, de les transformer et de les restituer (**Get2Go**) via une configuration déclarative en YAML, extensible grâce à des plugins WebAssembly (Wasm).

---

## 🎯 Positionnement & Concepts Clés

Conçu comme un **micro-ETL orienté fichiers** (exécution *one-shot* en CLI ou CI/CD), `2g2g` privilégie la simplicité, la portabilité (binaire Go unique sans dépendance CGO) et l'extensibilité :

* **Modes de traitement 1-1 et N-1 :** Convertit un fichier unique ou agrège plusieurs sources (listes explicites et patterns *glob*) vers une destination unique.
* **Configuration déclarative & dynamique :** Piloté par un fichier YAML validé par schéma, supportant l'injection de variables d'environnement (`${VAR}`).
* **Formats natifs & Templates :** Support natif des formats structurés (JSON, YAML, CSV, **JSONL**, **MessagePack**) ou génération de fichiers sur-mesure (Markdown, HTML, SQL, configs) via un moteur de templates (`text/template` + fonctions *Sprig*).
* **Extensibilité via WebAssembly :** Ajout de parsers, d'agrégateurs, d'actions de pipeline ou de serializers personnalisés via des plugins `.wasm` isolés.
* **Expérience Développeur (DX) :** Dépôt GitHub modèle (`2g2g-plugin-template`) prêt à cloner incluant un SDK qui abstrait la gestion mémoire Wasm.

---

## ✨ Fonctionnalités Principales

* **Interface CLI moderne (Cobra) :** Sous-commandes dédiées (`run`, `validate`, `inspect`), aide intégrée (`--help`) et auto-complétion shell (`2g2g completion`).
* **Validation de configuration (`validate`) :** Vérification syntaxique (via JSON Schema embarqué) et sémantique (existence des plugins et chemins) avant toute exécution.
* **Simulation sécurisée (`--dry-run`) :** Exécute l'intégralité du flux (*Extract → Aggregate → Transform*) et affiche un aperçu dans le terminal sans écrire sur le disque.
* **Inspection & Débogage (`inspect`) :** Conversion streaming **MessagePack → JSONL** permettant d'inspecter facilement les fichiers temporaires intermédiaires (`--keep-temp`) ou les archives `.msgpack`.
* **Gestion des erreurs (`strict` vs `tolerant`) :**
  * `strict` *(défaut)* : Arrêt immédiat et nettoyage à la moindre erreur.
  * `tolerant` : Poursuite du traitement en ignorant les éléments invalides, avec export optionnel des rejets en **JSONL** dans un fichier *Dead Letter Queue* (`dead_letter_file`).
* **Gestion mémoire adaptative :** Surveillance dynamique de la RAM disponible (avec facteur de sécurité **5×**) et bascule automatique vers des fichiers temporaires binaires (**MessagePack**) sur disque au-delà du seuil défini.

---

## 📝 Exemple de Configuration YAML

```yaml
on_error: "tolerant"                     # "strict" (défaut) ou "tolerant"
dead_letter_file: "output/errors.jsonl"  # Optionnel (exporté en JSONL lisible en mode tolerant)

from:
  - "data/users_*.json"
  - "data/extra_users.csv"
  - "archives/backup.msgpack"

to:
  file: "output/report_${ENV}.md"
  template: "templates/report.md.tmpl"   # Optionnel (si absent, sérialise selon l'extension de `file`)
  aggregate: "append"                    # "append" (défaut), "merge", "upsert", ou chemin vers un plugin .wasm
  pipeline:                              # Optionnel (0 à N actions exécutées sur les données agrégées)
    - action: dedup
      params:
        by: "email"
    - action: sort
      params:
        field: "created_at"
        order: "desc"
    - action: "./plugins/anonymize_ip.wasm"
      params:
        fields: ["ip_address"]
```

---

## 💻 Utilisation CLI

```bash
# Valider la syntaxe et le schéma d'un fichier de configuration
2g2g validate config.yaml

# Simuler l'exécution et prévisualiser le résultat sans écrire de fichier
2g2g run config.yaml --dry-run

# Exécuter le pipeline avec une limite mémoire explicite
2g2g run config.yaml --max-memory 256MB

# Inspecter un fichier binaire MessagePack (ou un fichier temporaire) en JSONL lisible
2g2g inspect temp/step_2.msgpack | jq .

# Générer l'auto-complétion shell (bash, zsh, fish, powershell)
2g2g completion zsh > _2g2g
```

---

## 📚 Documentation & Conception

* **[ARCHITECTURE.md](docs/ARCHITECTURE.md)** : Détails techniques sur la stack (`Cobra`, `wazero`, `Extism`, `Sprig`, `msgpack`), le cycle de vie du flux, la gestion hybride de la mémoire (`MemoryStore` / `TempFileStore` en MessagePack), la passerelle **MessagePack ↔ JSONL** et le contrat du SDK des plugins Wasm (`2g2g-plugin-template`).

---

## 🚀 Feuille de Route (MVP & Étapes)

* [ ] **Étape 1 (MVP) :** CLI Cobra (`run`, `validate`), formats JSON & YAML, action native `sort`, `MemoryStore` (moniteur RAM 5×) et exécution d'un premier plugin Wasm via Extism.
* [ ] **Étape 2 (Formats & Rendu) :** Ajout des formats CSV, JSONL, MessagePack, du moteur de templates (`text/template` + Sprig) et du `TempFileStore` (passerelle MessagePack ↔ JSONL + `2g2g inspect`).
* [ ] **Étape 3 (Pipeline & DX) :** Enrichissement des actions natives (`merge`, `upsert`, `dedup`, `filter`), validation JSON Schema complète et publication de `2g2g-plugin-template`.

---

## 📄 Licence

Distribué sous licence **MIT** — libre d'utilisation, d'audit et d'amélioration.
Créé par [@ysamu-dev](https://github.com).