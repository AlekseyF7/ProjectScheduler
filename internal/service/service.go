package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/sheeiavellie/go-yandexgpt"
)

type Service struct {
	provider *yandexgpt.YandexGPTClient
}

func New(client *yandexgpt.YandexGPTClient) Service {
	return Service{
		provider: client,
	}
}

func (service *Service) PromptToSchedule(prompt string) (string, error) {
	const op string = "internal.service.service.PromptToSchedule" //op == operation
	request := yandexgpt.YandexGPTRequest{
		ModelURI: yandexgpt.MakeModelURI("uri123213123", yandexgpt.YandexGPTModel),
		CompletionOptions: yandexgpt.YandexGPTCompletionOptions{
			Stream:      false,
			Temperature: 0.1,
			MaxTokens:   1000,
		},
		Messages: []yandexgpt.YandexGPTMessage{
			{
				Role: yandexgpt.YandexGPTMessageRoleSystem,
				Text: "Сформируй расписание уроков на учебную неделю для нескольких классов по переданным предметам, предметы будут переданы таким образом: \"предмет\"=\"ТРЕБУЕМОЕ количество уроков по этому предмету В ЭТУ НЕДЕЛЮ ДЛЯ КАЖДОГО КЛАССА\". В неделе 6 учебных дней: понедельник, вторник, среда, четверг, пятница, суббота. В день МАКСИМУМ 6 уроков. В расписании РОВНО ЗАПРАШИВАЕМОЕ ЧИСЛО УРОКОВ ЗА НЕДЕЛЮ ДЛЯ КАЖДОГО КЛАССА. Количество уроков у разных классов может быть разное. Пожалуйста, дай ответ как json представленный в формате строки по такому образцу:\"{\n\"days\":[\n{\n\"dayTitle\":\"\"\n\"dayClasses\":[\n{\n\"classLetter\":\"\"\n\"subjects\":[\n{\n\"subjectNumber\":0\n\"subjectName\":\"\"\n}\n]\n},\n]\n},\n]\n}\" И НЕ ПРИСЫЛАЙ НИЧЕГО КРОМЕ ЭТОГО ОТВЕТА.",
			}, {
				Role: yandexgpt.YandexGPTMessageRoleUser,
				Text: prompt,
			},
		},
	}

	response, err := service.provider.CreateRequest(context.Background(), request)

	log.Printf("%v", response.Result.Alternatives[0].Message.Text)
	if err != nil {
		return "models.TestStr{}", fmt.Errorf("%s: execute statement: %w", op, err)
	}

	result := strings.Trim(response.Result.Alternatives[0].Message.Text, "```")
	return result, nil
}

func (service *Service) PromptToScheduleDeepSeek(prompt string) (string, error) {
	apiKey := "КАКОЙ-ТО АПИ КЛЮЧ"
	url := "https://api.deepseek.com/chat/completions" // уточните точный URL API

	requestBody, _ := json.Marshal(map[string]interface{}{
		"model": "deepseek-chat", // или другая модель
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"stream": false,
	})

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	log.Printf("Ответ от API: %v", result)
	return "", nil
}

func (service *Service) PromptToScheduleYandex(prompt string) (string, error) {
	apiKey := "КАКОЙ-ТО АПИ КЛЮЧ"
	url := "https://api.deepseek.com/chat/completions" // уточните точный URL API

	requestBody, _ := json.Marshal(map[string]interface{}{
		"model": "deepseek-chat", // или другая модель
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"stream": false,
	})

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	log.Printf("Ответ от API: %v", result)
	return "", nil
}
