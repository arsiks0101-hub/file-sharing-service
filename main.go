package main

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const uploadDir = "./uploads"

func main() {
	os.MkdirAll(uploadDir, 0755)

	// Главная страница: считываем папку и рендерим index.html
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		entries, err := os.ReadDir(uploadDir)
		if err != nil {
			http.Error(w, "Не удалось прочитать директорию", http.StatusInternalServerError)
			return
		}

		var files []string
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, entry.Name())
			}
		}

		// Загружаем HTML из отдельного файла index.html
		tmpl, err := template.ParseFiles("index.html")
		if err != nil {
			http.Error(w, "Не удалось загрузить index.html: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Передаем массив файлов в шаблон
		tmpl.Execute(w, files)
	})

	// Обработчик загрузки файла
	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		r.ParseMultipartForm(10 << 20) // Лимит 10 MB

		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Не удалось получить файл", http.StatusBadRequest)
			return
		}
		defer file.Close()

		dstPath := filepath.Join(uploadDir, header.Filename)
		dst, err := os.Create(dstPath)
		if err != nil {
			http.Error(w, "Не удалось сохранить файл", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Ошибка записи", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
