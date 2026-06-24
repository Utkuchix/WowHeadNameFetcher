package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/diggernaut/goquery"
)

func main() {
	var language string
	var filename string
	// read arguments from command line

	// read language locale from command line
	flag.StringVar(&language, "language", "", "language locale for wowhead, for english just leave empty, for example en or ru")
	flag.StringVar(&language, "l", "", "language locale for wowhead, for example en or ru")

	// read filename for profession lua file
	flag.StringVar(&filename, "filename", "", "path to file for profession lua file, for example ../Professions/Cooking.lua")
	flag.StringVar(&filename, "f", "", "path to file for profession lua file, for example ../Professions/Cooking.lua")

	flag.Parse()

	if filename == "" {
		log.Fatal("filename is required, use -f or -filename to specify the path to the file")
	}

	if language == "" {
		log.Fatal("language is required, use -l or -language to specify the language, for example en or ru")
	}

	fre := regexp.MustCompile(`([A-z]+)\.lua$`)
	match := fre.FindStringSubmatch(filename)
	if match == nil {
		log.Fatal("filename is not a valid lua file, it must end with .lua")
	}
	profession := match[1]

	// read lua file
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	idmap := make(map[string]bool)
	re := regexp.MustCompile(`(\d+),`)
	re2 := regexp.MustCompile(`shouldCraft\s*\=\s*\{\s*(\d+)\s*\}`)
	for _, line := range strings.Split(string(data), "\n") {
		match := re.FindStringSubmatch(line)
		if match != nil {
			idmap[match[1]] = true
		}
		match = re2.FindStringSubmatch(line)
		if match != nil {
			idmap[match[1]] = true
		}
	}
	total := len(idmap)
	log.Printf("Total items to fetch: %d\n", total)
	var ids []int
	for id := range idmap {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			log.Fatal(err)
		}
		ids = append(ids, idInt)
	}
	file, err := os.OpenFile(profession+"_"+language+".txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	slices.Sort(ids)
	http.DefaultClient.Timeout = 30 * time.Second
	// http.DefaultClient.Transport = &http.Transport{
	// 	Proxy: http.ProxyURL(proxyURL),
	// 	Timeout: 10 * time.Second,
	// }
	for _, id := range ids {
		try := true
		for try {
			try = false
			log.Printf("Fetching item: %d\n", id)
			request, err := http.Get("https://www.wowhead.com/wotlk/" + language + "/spell=" + strconv.Itoa(id))
			if err != nil {
				log.Printf("Error: %v\n", err)
				try = true
			} else {
				defer request.Body.Close()
				body, err := io.ReadAll(request.Body)
				if err != nil {
					log.Printf("Error: %v\n", err)
					try = true
				} else {
					htmlContent := strings.NewReader(string(body))
					doc, _ := goquery.NewDocumentFromReader(htmlContent)
					title := doc.Find("div > h1").First().Text()
					if title != "" {
						fmt.Fprintf(file, "%s[\"%d\"] = \"%s\"\n", profession, id, title)
						time.Sleep(1 * time.Second)
					} else {
						title := doc.Find("title").First().Text()
						if strings.Contains(title, "The request could not be satisfied") {
							log.Println("Temporary banned, waiting 5 minutes")
							time.Sleep(5 * time.Minute)
							try = true
						} else {
							log.Println(string(body))
							log.Fatal("title is empty for item:", id)
						}
					}
				}
			}
		}
	}
}
