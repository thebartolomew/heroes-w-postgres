package database

import (
	"database/sql"
	"encoding/json"
	"justice-league/models"
	"os"

	_ "github.com/lib/pq" // Импорт драйвера (важно!)
)

//// Подключение к базе
//func ConnectDB() (*sql.DB, error) {
//	connStr := os.Getenv("DB_URL")
//	if connStr == "" {
//		connStr = "user=postgres password=tamayoSama1769 dbname=postgres sslmode=disable"
//	}
//
//	return sql.Open("postgres", connStr)
//}

func ConnectDB() (*sql.DB, error) {
	connStr := os.Getenv("DB_URL")
	if connStr == "" {
		// Данные для подключения к базе ВНЕ докера (твоя локальная БД в Windows)
		// Убедись, что порт 5433 совпадает с тем, что ты прописал в портах docker-compose
		connStr = "host=localhost port=5433 user=user password=password dbname=justice_league sslmode=disable"
	}

	return sql.Open("postgres", connStr)
}

//func SaveHero(db *sql.DB, h models.Character) error {
//	// Маршалим все вложенные структуры в JSON
//	pStats, _ := json.Marshal(h.Powerstats)
//	appear, _ := json.Marshal(h.Appearance)
//	bio, _ := json.Marshal(h.Biography)
//	work, _ := json.Marshal(h.Work)
//	conn, _ := json.Marshal(h.Connections)
//	imgs, _ := json.Marshal(h.Images)
//
//	query := `
//        INSERT INTO heroes (external_id, name, slug, powerstats, appearance, biography, work, connections, images)
//        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
//        ON CONFLICT (external_id) DO UPDATE SET
//            name = EXCLUDED.name,
//            powerstats = EXCLUDED.powerstats;`
//
//	_, err := db.Exec(query, h.Id, h.Name, h.Slug, pStats, appear, bio, work, conn, imgs)
//	return err
//}

func GetHeroesFromDB(db *sql.DB, limit int) ([]models.Character, error) {
	query := `SELECT external_id, name, slug, images FROM heroes LIMIT $1`
	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var league []models.Character
	for rows.Next() {
		var h models.Character
		var imgsJSON []byte

		err := rows.Scan(&h.Id, &h.Name, &h.Slug, &imgsJSON)
		if err != nil {
			return nil, err
		}

		json.Unmarshal(imgsJSON, &h.Images)
		league = append(league, h)
	}
	return league, nil
}

func SearchHeroes(db *sql.DB, name string) ([]models.Character, error) {
	// ILIKE позволяет искать без учета регистра (Batman и batman — одно и то же)
	// %name% означает, что ищем подстроку в любом месте имени
	query := `SELECT external_id, name, slug, images FROM heroes WHERE name ILIKE $1`

	rows, err := db.Query(query, "%"+name+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.Character
	for rows.Next() {
		var h models.Character
		var imgsJSON []byte

		// Сканируем данные из строки БД в переменные
		err := rows.Scan(&h.Id, &h.Name, &h.Slug, &imgsJSON)
		if err != nil {
			return nil, err
		}

		// Декодируем JSON картинок обратно в структуру
		json.Unmarshal(imgsJSON, &h.Images)
		results = append(results, h)
	}

	// Проверяем, не возникло ли ошибок при итерации
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func GetHeroDetailFromDB(db *sql.DB, id string) (*models.Character, error) {
	query := `SELECT external_id, name, slug, powerstats, appearance, biography, work, connections, images 
              FROM heroes WHERE external_id = $1`

	var h models.Character
	var pStats, appear, bio, work, conn, imgs []byte

	// Выполняем запрос для одной строки
	err := db.QueryRow(query, id).Scan(
		&h.Id, &h.Name, &h.Slug,
		&pStats, &appear, &bio, &work, &conn, &imgs,
	)
	if err != nil {
		return nil, err
	}

	// Декодируем все JSON-поля обратно в структуру Character
	json.Unmarshal(pStats, &h.Powerstats)
	json.Unmarshal(appear, &h.Appearance)
	json.Unmarshal(bio, &h.Biography)
	json.Unmarshal(work, &h.Work)
	json.Unmarshal(conn, &h.Connections)
	json.Unmarshal(imgs, &h.Images)

	return &h, nil
}
