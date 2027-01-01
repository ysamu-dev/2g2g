package template

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/Masterminds/sprig/v3"
)

// IsInline détermine si la valeur configurée est un template inline plutôt qu'un chemin de fichier.
func IsInline(tmplValue string) bool {
	return strings.Contains(tmplValue, "{{") || strings.Contains(tmplValue, "\n")
}

// Render résout le template (fichier ou inline) et génère la sortie formatée pour outFile.
func Render(tmplValue string, outFile string, items []store.Item) ([]byte, error) {
	rawTmpl, err := loadTemplateContent(tmplValue)
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New("output").Funcs(safeFuncMap()).Parse(rawTmpl)
	if err != nil {
		return nil, fmt.Errorf("template parse error: %w", err)
	}

	// Mode global : l'utilisateur gère explicitement l'itération sur la collection
	if strings.Contains(rawTmpl, "{{ range") || strings.Contains(rawTmpl, "{{- range") {
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, items); err != nil {
			return nil, fmt.Errorf("template execution error: %w", err)
		}
		return buf.Bytes(), nil
	}

	// Mode simplifié par élément : exécution automatique sur chaque item
	renderedItems := make([]string, 0, len(items))
	for i, item := range items {
		var itemBuf bytes.Buffer
		if err := tmpl.Execute(&itemBuf, map[string]any(item)); err != nil {
			return nil, fmt.Errorf("template execution error at item %d: %w", i, err)
		}
		renderedItems = append(renderedItems, itemBuf.String())
	}

	// Assemblage automatique en tableau JSON valide si le fichier cible est .json
	if strings.EqualFold(filepath.Ext(outFile), ".json") {
		return assembleJSONArray(renderedItems)
	}

	if len(renderedItems) == 0 {
		return []byte{}, nil
	}
	return []byte(strings.Join(renderedItems, "\n") + "\n"), nil
}

// loadTemplateContent retourne le contenu brut du template (depuis un fichier ou directement en ligne).
func loadTemplateContent(tmplValue string) (string, error) {
	if IsInline(tmplValue) {
		return tmplValue, nil
	}
	raw, err := os.ReadFile(tmplValue)
	if err != nil {
		return "", fmt.Errorf("unable to read template file (%s): %w", tmplValue, err)
	}
	return string(raw), nil
}

// safeFuncMap construit la table de fonctions Sprig en bloquant l'accès aux variables d'environnement.
func safeFuncMap() template.FuncMap {
	funcs := sprig.TxtFuncMap()
	delete(funcs, "env")
	delete(funcs, "expandenv")
	return funcs
}

// assembleJSONArray assemble et reformate les fragments JSON rendus en un tableau JSON valide.
func assembleJSONArray(fragments []string) ([]byte, error) {
	rawArray := "[" + strings.Join(fragments, ",") + "]"
	var parsed []any
	if err := json.Unmarshal([]byte(rawArray), &parsed); err != nil {
		return nil, fmt.Errorf("rendered JSON template produced invalid JSON: %w", err)
	}
	return json.MarshalIndent(parsed, "", "  ")
}
