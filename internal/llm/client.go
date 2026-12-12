package llm

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// client.go ต้องการ อะไรเข้า และส่ง อะไรออก?
// เข้า  → apiKey, message จาก user
// ออก  → text จาก Claude

func Send(apiKey string, message string) (string, error) {
	//ก่อนจะส่ง HTTP ได้ ต้องเตรียมอะไรก่อน? -> สร้าง request struct
	req := Request{
		Model:     "openai/gpt-oss-120b",
		MaxTokens: 1024,
		Messages: []Message{
			{
				Role:    "user",
				Content: message,
			},
		},
	}
	//มี req แล้ว แต่ HTTP ต้องการ JSON ไม่ใช่ struct — ต้องแปลงยังไง?
	// แปลง req → JSON
	// แปลง struct → JSON ใช้ json.Marshal
	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	// มี JSON แล้ว — ต้องสร้าง HTTP request ยังไง?
	httpReq, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer " + apiKey)
	httpReq.Header.Set("content-type", "application/json")
	

	// ส่ง request
	client := http.Client{}
	resp, err := client.Do(httpReq) //เปิด connection + ส่ง request + รับ response
	if err != nil{
		return "", err
	}
	defer resp.Body.Close() //defer คือสั่งให้รันคำสั่งนั้น ตอนที่ function จบ ถ้าลืม defer จะเกิด memory leak


	// อ่าน body ก่อน
	respBody, err := io.ReadAll(resp.Body)
	if err != nil{
		return "", err
	}

	// แปลง json -> struct
	var result Response
	err = json.Unmarshal(respBody, &result)
	if err != nil{
		return "", err
	}

	return result.Choices[0].Message.Content, nil

}
