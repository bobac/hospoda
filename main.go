package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type FileInfo struct {
	Name    string
	Path    string
	IsDir   bool
	Size    int64
	ModTime string
}

type PageData struct {
	Files     []FileInfo
	ParentDir string
}

// Funkce pro formátování velikosti souboru
func formatFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func main() {
	// Získání cesty k adresáři z argumentů příkazové řádky
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	// Absolutní cesta k adresáři
	absDir, err := filepath.Abs(dir)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Získání cesty z URL
		path := r.URL.Path
		if path == "/" {
			path = absDir
		} else {
			path = filepath.Join(absDir, strings.TrimPrefix(path, "/"))
		}

		// Kontrola existence cesty
		info, err := os.Stat(path)
		if err != nil {
			http.Error(w, "Soubor nebo adresář neexistuje", http.StatusNotFound)
			return
		}

		// Pokud je to soubor, stáhneme ho
		if !info.IsDir() {
			http.ServeFile(w, r, path)
			return
		}

		// Pro adresář zobrazíme obsah
		files, err := os.ReadDir(path)
		if err != nil {
			http.Error(w, "Nelze číst adresář", http.StatusInternalServerError)
			return
		}

		var fileInfos []FileInfo
		for _, file := range files {
			info, err := file.Info()
			if err != nil {
				continue
			}

			fileInfos = append(fileInfos, FileInfo{
				Name:    file.Name(),
				Path:    filepath.Join("/", strings.TrimPrefix(path, absDir), file.Name()),
				IsDir:   file.IsDir(),
				Size:    info.Size(),
				ModTime: info.ModTime().Format("02.01.2006 15:04:05"),
			})
		}

		// Získání cesty k rodičovskému adresáři
		parentDir := filepath.Dir(strings.TrimPrefix(path, absDir))
		if parentDir == "." {
			parentDir = "/"
		}

		pageData := PageData{
			Files:     fileInfos,
			ParentDir: parentDir,
		}

		tmpl := template.Must(template.New("files").Funcs(template.FuncMap{
			"formatSize": formatFileSize,
		}).Parse(`
<!DOCTYPE html>
<html>
<head>
    <title>Prohlížeč souborů</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        table { border-collapse: collapse; width: 100%; }
        th, td { padding: 8px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background-color: #f2f2f2; }
        a { text-decoration: none; color: #0066cc; }
        a:hover { text-decoration: underline; }
        .up-button {
            display: inline-block;
            padding: 8px 16px;
            background-color: #4CAF50;
            color: white;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            margin-bottom: 16px;
            text-decoration: none;
        }
        .up-button:hover {
            background-color: #45a049;
        }
    </style>
</head>
<body>
    <h1>Prohlížeč souborů</h1>
    <a href="{{.ParentDir}}" class="up-button">↑ Nahoru</a>
    <table>
        <tr>
            <th>Název</th>
            <th>Velikost</th>
            <th>Poslední změna</th>
        </tr>
        {{range .Files}}
        <tr>
            <td>
                {{if .IsDir}}
                    <a href="{{.Path}}">📁 {{.Name}}</a>
                {{else}}
                    <a href="{{.Path}}">📄 {{.Name}}</a>
                {{end}}
            </td>
            <td>{{if .IsDir}}-{{else}}{{formatSize .Size}}{{end}}</td>
            <td>{{.ModTime}}</td>
        </tr>
        {{end}}
    </table>
</body>
</html>
`))

		err = tmpl.Execute(w, pageData)
		if err != nil {
			http.Error(w, "Chyba při generování stránky", http.StatusInternalServerError)
			return
		}
	})

	fmt.Printf("Server běží na http://localhost:8080\n")
	fmt.Printf("Prohlíží se adresář: %s\n", absDir)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
