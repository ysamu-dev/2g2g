# 🧩 Plugins WebAssembly (`examples/plugins/`)

Ce dossier accueille les fichiers binaires WebAssembly (`.wasm`) utilisés par les exemples et les tests d'intégration de **2g2g**.

---

## ⚡ Faire fonctionner les exemples (`mask.wasm`)

Pour éviter de versionner des binaires compilés dans ce dépôt, le fichier `mask.wasm` référencé dans `../use_plugin/config.yaml` (et exécuté par `internal/wasm/runner_test.go`) est généré depuis le dépôt modèle officiel **[2g2g-template-plugin](https://github.com/ysamu-dev/2g2g-template-plugin)**.

1. **Suivez les instructions de build** du dépôt `github.com/ysamu-dev/2g2g-template-plugin` pour générer le fichier `plugin.wasm` d'exemple.
2. **Copiez le binaire généré** dans ce dossier sous le nom **`mask.wasm`** :
   ```text
   examples/plugins/mask.wasm
   ```
3. **Testez le pipeline complet** depuis la racine de `2g2g` :
   ```bash
   # Lancer les tests d'intégration Wasm
   go test -count=1 -v ./internal/wasm/...

   # Simuler l'exécution de l'exemple complet
   go run . run examples/use_plugin/config.yaml --dry-run -v
   ```

---

## 🔌 Contrat d'interface avec `2g2g`

**2g2g** exécute tout fichier `.wasm` compatible **Extism** dans une sandbox isolée, quel que soit le langage utilisé pour le produire.

### Fonctions exportées supportées
Selon l'étape du fichier YAML où le plugin est référencé, `2g2g` appelle la fonction exportée correspondante :

| Emplacement dans `config.yaml` | Fonction Wasm appelée | Rôle |
| :--- | :--- | :--- |
| `from` | `parse` | Convertit des octets bruts en liste d'objets pivot |
| `to.aggregate` | `aggregate` | Fusionne plusieurs jeux de données |
| `to.pipeline` | `transform` | Transforme, filtre ou enrichit les données |
| `to.file` | `serialize` | Formate les données finales avant écriture sur disque |

### Format des échanges (JSON)
* **Entrée reçue par le plugin :**
  ```json
  {
    "data": [
      { "id": 1, "name": "Alice", "role": "admin" }
    ],
    "params": {
      "fields": ["role"],
      "replacement": "[CONFIDENTIAL]"
    }
  }
  ```
* **Sortie renvoyée par le plugin :** La nouvelle liste d'enregistrements sérialisée en JSON.

---

## 🚀 Créer votre propre plugin

Pour démarrer un nouveau plugin (Go, Rust, JavaScript/TypeScript, Python, etc.), consultez le guide complet et le fichier de build multi-OS dans le dépôt modèle :

👉 **[github.com/ysamu-dev/2g2g-template-plugin](https://github.com/ysamu-dev/2g2g-template-plugin)**
