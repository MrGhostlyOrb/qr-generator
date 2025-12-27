package main

import (
	"bufio"
	"fmt"
	"image/color"
	"net/url"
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
	var backgroundColour = color.RGBA{255, 255, 255, 0}
	var foregroundColour = color.RGBA{255, 0, 0, 255}
	if len(os.Args) == 2 {
		link = os.Args[1]
	} else {
		reader := bufio.NewReader(os.Stdin)
		fmt.Println("QR type")
		fmt.Println("1: link")
		fmt.Println("2: wifi")
		fmt.Print("Enter QR option: ")
		option, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Unable to read string: %s", err)
		}
		optionTrimmed := strings.TrimSpace(option)
		if optionTrimmed == "1" {
			fmt.Print("Enter link: ")
			link, err = reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Unable to read string: %s", err)
			}
			link = strings.TrimSpace(link)
			link_url, err := url.Parse(link)
			if err != nil {
				fmt.Printf("Unable to parse url: %s", err)
			}
			fileName := strings.ReplaceAll(link_url.Host, ".", "_")
			err = qrcode.WriteColorFile(link, qrcode.Medium, 255, backgroundColour, foregroundColour, fmt.Sprintf("qr_%s.png", fileName) , 1)
			if err != nil {
				fmt.Printf("Unable to generate QR code: %s", err)
			}
			fmt.Printf("QR code generated and saved as '%s'\n", fmt.Sprintf("qr_%s.png", fileName))
		}
		if optionTrimmed == "2" {
			fmt.Println("Security Options")
			fmt.Println("1: WPA")
			fmt.Println("2: WEP")
			fmt.Println("3: WPA2-EAP")
			fmt.Println("4: nopass")
			fmt.Print("Enter security option: ")
			option, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Unable to read string: %s", err)
			}
			optionTrimmed := strings.TrimSpace(option)
			security := ""
			if optionTrimmed == "1" {
				security = "WPA"
			}
			if optionTrimmed == "2" {
				security = "WEP"
			}
			if optionTrimmed == "3" {
				security = "WPA2-EAP"
			}
			if optionTrimmed == "4" {
				security = "nopass"
			}
			fmt.Print("SSID\n")
			fmt.Print("Enter SSID: ")
			ssid, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Unable to read string: %s", err)
			}
			ssidTrimmed := strings.TrimSpace(ssid)
			fmt.Println("Hidden")
			fmt.Println("1: yes")
			fmt.Println("2: no")
			fmt.Print("Enter hidden option: ")
			hidden, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Unable to read string: %s", err)
			}
			hiddenTrimmed := strings.TrimSpace(hidden)
			if hiddenTrimmed == "1" {
				hidden = "true"
			}
			if hiddenTrimmed == "2" {
				hidden = "false"
			}
			passwordTrimmed := ""
			if optionTrimmed == "4" {
				fmt.Println("PASSWORD")
				fmt.Print("Enter password: ")
				password, err := reader.ReadString('\n')
				if err != nil {
					fmt.Printf("Unable to read string: %s", err)
				}
				passwordTrimmed = strings.TrimSpace(password)
			}
			wifi := fmt.Sprintf("WIFI:T:%s;S:%s;P:%s;H:%s;;", security, ssidTrimmed, passwordTrimmed, hidden)
			fmt.Println(wifi)
			fileName := fmt.Sprintf("qr_%s.png", ssidTrimmed)
			err = qrcode.WriteColorFile(wifi, qrcode.Medium, 256, backgroundColour, foregroundColour, fileName, 1)
			if err != nil {
				fmt.Printf("Unable to generate QR code: %s", err)
			}
			fmt.Printf("QR code generated and saved as '%s'\n", fileName)
		}
	}

}
