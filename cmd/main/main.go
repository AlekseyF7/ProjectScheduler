package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"main/internal/models"
	"main/internal/service"
	"net/http"

	"github.com/sheeiavellie/go-yandexgpt"
)

func main() {
	//создаю нового клиента искуств. интеллекта
	client := yandexgpt.NewYandexGPTClientWithAPIKey("КАКОЙ-ТО АПИ КЛЮЧ")

	//создаю новый сервис для создания расписания и помещаю в него клиент gpt
	srv := service.New(client)

	//
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../../web/main.html")
	})

	//
	http.HandleFunc("/schedule", func(w http.ResponseWriter, r *http.Request) {

		classes := r.FormValue("classes")
		subjects := r.FormValue("subjects")
		constrains := r.FormValue("constrains")

		message := "Классы: %s. Предметы: %s. Дополнительные требования к расписанию: %s"
		prompt := fmt.Sprintf(
			message,
			classes,
			subjects,
			constrains)

		log.Println(prompt)
		result, err := srv.PromptToSchedule(prompt)
		if err != nil {
			log.Printf(err.Error())
			return
		}

		var schedule models.Schedule
		err = json.Unmarshal([]byte(result), &schedule)
		if err != nil {
			log.Printf(err.Error())
			return
		}

		tmpl, err := template.ParseFiles("../../web/schedule.html")
		err = tmpl.Execute(w, schedule)
		if err != nil {
			log.Printf(err.Error())
			return
		}
	})

	err := http.ListenAndServe(":8181", nil)
	if err != nil {
		panic(err)
		return
	}
}
