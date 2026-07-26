package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	// 1. Создаем папку "uploads" при запуске, если её еще нет
	uploadDir := "./uploads"
	os.MkdirAll(uploadDir, 0755)

	// Главная страница (отдает наш index.html)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	// 2. Обработчик загрузки файла
	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, что запрос действительно отправлен методом POST
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Получаем файл из запроса по имени поля "file" (оно указано в input в HTML)
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Не удалось получить файл", http.StatusBadRequest)
			return
		}
		defer file.Close() // Закрываем файл в самом конце, чтобы не было утечки памяти

		// Создаем путь, куда сохранить файл (папка uploads + имя файла)
		dstPath := filepath.Join(uploadDir, header.Filename)

		// Создаем пустой файл на диске сервера
		dst, err := os.Create(dstPath)
		if err != nil {
			http.Error(w, "Не удалось сохранить файл на сервере", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		// Копируем содержимое из запроса в наш новый файл на диске
		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Ошибка при копировании файла", http.StatusInternalServerError)
			return
		}

		// После успешной загрузки возвращаем пользователя обратно на главную страницу
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	// Запуск сервера
	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
