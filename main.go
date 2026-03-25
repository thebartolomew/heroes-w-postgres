package main

import (
	"fmt"
	"html/template"
	"justice-league/database"
	"log"
	"net/http"
	"os"
)

func main() {
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	// ВАЖНО: Если база уже заполнена (563 записи есть),
	// этот блок с загрузкой из API ниже можно удалить или закомментировать!
	//allHeroes, err := api.GetAllHeroes()
	//if err != nil {
	//	log.Println("Ошибка получения героев из API:", err)
	//}
	//for _, h := range allHeroes {
	//	database.SaveHero(db, h)
	//}
	//fmt.Println("✅ База данных успешно заполнена героями!")

	// 1. Статика
	fs := http.FileServer(http.Dir("./anime gallery"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// 2. Главная страница (Берем из БД!)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		// Теперь никаких циклов с API. Берем 24 героя из базы.
		league, err := database.GetHeroesFromDB(db, 24)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		tmpl, err := template.ParseFiles("./anime gallery/index.html")
		if err != nil {
			http.Error(w, "Ошибка шаблона: "+err.Error(), 500)
		}
		tmpl.Execute(w, league)
		fmt.Println("Пришел запрос:", r.URL.Path)

	})

	// 3. ПОИСК (Вот сюда вписываем SearchHeroes)
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("hero_id")
		fmt.Println("Ищем героя:", query) // Добавь это, чтобы видеть запрос в консоли

		results, err := database.SearchHeroes(db, query)
		if err != nil {
			fmt.Println("Ошибка поиска:", err)
			http.Error(w, "Ошибка поиска: "+err.Error(), 500)
			return
		}
		fmt.Printf("Найдено героев: %d\n", len(results))

		tmpl, err := template.ParseFiles("./anime gallery/index.html")
		if err != nil {
			http.Error(w, "Ошибка шаблона: "+err.Error(), 500)
		}
		tmpl.Execute(w, results)
		fmt.Println("Пришел запрос:", r.URL.Path)

	})

	// 4. Детальная страница героя (из БД)
	http.HandleFunc("/hero/", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/hero/"):]

		// Раньше тут было api.GetHero(id), теперь тянем из своей базы:
		hero, err := database.GetHeroDetailFromDB(db, id)
		if err != nil {
			log.Printf("Ошибка получения героя %s из БД: %v", id, err)
			http.Error(w, "Герой не найден в базе", 404)
			return
		}

		tmpl, err := template.ParseFiles("./anime gallery/details.html")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		tmpl.Execute(w, hero)
		fmt.Println("Пришел запрос:", r.URL.Path)

	})

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 Сервер запущен: %s\n", port)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
