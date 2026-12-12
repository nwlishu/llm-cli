package cli

import (
	"bufio"
	"fmt"
	"llm-cli/internal/llm"
	"os"
)

// function นี้ต้องการ อะไรเข้า และทำ อะไร?

func Start(apiKey string){
	scanner := bufio.NewScanner(os.Stdin) // อ่านข้อความจาก input ทีละบรรทัดครับ

	for scanner.Scan(){ //เพิ่ม loop
		text := scanner.Text()

		if text == "exit" {
			return 
		}

		response, err := llm.Send(apiKey,text)
		if err != nil{
			fmt.Println("err:", err)
			continue
		}
		fmt.Println(response)
	}
}