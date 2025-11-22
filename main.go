package main

import (
	"bufio"
	"fmt"
	"image/color"
	"os"
	"strings"

	"github.com/skip2/go-qrcode"
)

func main() {
	// htmlContent := `
	// <!DOCTYPE html>
	// <html lang="en">
	// <head>
	// 	<meta charset="UTF-8">
	// 	<title>QR Site</title>
	// 	<style>
	// 		body { font-family: sans-serif; text-align: center; margin-top: 50px; }
	// 	</style>
	// </head>
	// <body>
	// 	<h1>Welcome to My QR Site!</h1>
	// 	<p>This is a self-contained offline website served via QR code.</p>
	// </body>
	// </html>`
	// encodedHTML := base64.StdEncoding.EncodeToString([]byte(htmlContent))
	// dataURI := "data:text/html;base64," + encodedHTML
	var link string
	var err error
	if len(os.Args) == 2 {
		link = os.Args[1]
	} else {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter link: ")
		link, err = reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Unable to read string: %s", err)
		}
	}
	link = strings.TrimSpace(link)
	fileName := strings.ReplaceAll(link, ".", "_")
	fileName = strings.ReplaceAll(fileName, "https://", "")
	err = qrcode.WriteColorFile(link, qrcode.Medium, 256, color.RGBA{0, 0, 0, 0}, color.RGBA{255, 0, 0, 255}, fmt.Sprintf("qr_%s.png", fileName))
	if err != nil {
		fmt.Printf("Unable to generate QR code: %s", err)
	}
	fmt.Printf("QR code generated and saved as '%s'\n", fmt.Sprintf("qr_%s.png", fileName))
}
