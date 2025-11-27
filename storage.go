package main

import (
	"encoding/json"
	"log"
	"os"
)

const dataFile = "data.json"

// saveData сохраняет текущие данные в файл
func saveData() {
	storeMutex.RLock()
	defer storeMutex.RUnlock()

	// Создаем копию данных для сериализации
	data := make(map[int]*CheckResult)
	for k, v := range resultsStore {
		// Создаем копию для избежания гонки данных
		linksCopy := make(map[string]string)
		for lk, lv := range v.Links {
			linksCopy[lk] = lv
		}

		data[k] = &CheckResult{
			ID:    v.ID,
			Links: linksCopy,
			Time:  v.Time,
		}
	}

	// Сериализуем данные в JSON
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("Ошибка сериализации данных: %v", err)
		return
	}

	// Записываем данные в файл
	err = os.WriteFile(dataFile, jsonData, 0644)
	if err != nil {
		log.Printf("Ошибка записи данных в файл: %v", err)
		return
	}

	log.Println("Данные успешно сохранены")
}

// loadData загружает данные из файла при запуске
func loadData() {
	// Проверяем существование файла
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		log.Println("Файл данных не найден")
		return
	}

	// Читаем данные из файла
	jsonData, err := os.ReadFile(dataFile)
	if err != nil {
		log.Printf("Ошибка чтения файла данных: %v", err)
		return
	}

	// Десериализуем данные из JSON
	var data map[int]*CheckResult
	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		log.Printf("Ошибка десериализации данных: %v", err)
		return
	}

	// Загружаем данные в хранилище
	storeMutex.Lock()
	defer storeMutex.Unlock()

	resultsStore = make(map[int]*CheckResult)
	for k, v := range data {
		resultsStore[k] = v
		// Обновляем максимальный ID
		if v.ID >= currentID {
			currentID = v.ID + 1
		}
	}

	log.Printf("Загружено %d записей из файла данных", len(resultsStore))
}
