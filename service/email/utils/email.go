package utils

import (
	"fmt"
	"math/rand"
	"mime"
	"net/smtp"
	"strings"
)

func generateRandomCode() string {
	var b strings.Builder
	b.Grow(4)

	for i := 0; i < 4; i++ {
		b.WriteByte(byte('0' + rand.Intn(10)))
	}

	return b.String()
}

func SendEmail(from string) (string, error) {
	authorizedCode := "wqfmetoqtdeobjad"
	host := "smtp.qq.com"
	port := "587"

	auth := smtp.PlainAuth("", from, authorizedCode, host)

	subject := "Subject: 测试邮件\r\n"
	code := generateRandomCode()
	body := fmt.Sprintf("有效期10分钟;验证码：%s", code)

	// 注意：Subject 含中文要用 QEncoding，否则可能乱码/拒收
	msg := []byte(
		"From: " + from + "\r\n" +
			"To: " + from + "\r\n" +
			"Subject: " + mime.QEncoding.Encode("UTF-8", subject) + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body + "\r\n",
	)

	return code, smtp.SendMail(host+":"+port, auth, from, []string{from}, msg)
}
