package trace

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/jedib0t/go-pretty/table"
	"github.com/lpsm-dev/loli/internal/consts"
	log "github.com/lpsm-dev/loli/internal/log"
	"github.com/lpsm-dev/loli/internal/types"
	"github.com/lpsm-dev/loli/internal/utils"
	"github.com/muesli/termenv"
)

// SearchAnimeByFile function
func SearchAnimeByFile(animeFile string, pretty bool) {
	searchURL := consts.TraceMoeSearchAnimeByFile
	log.Infoln(searchURL)

	termenv.DefaultOutput().HideCursor()
	defer termenv.DefaultOutput().ShowCursor()

	s := spinner.New(spinner.CharSets[39], 100*time.Millisecond)
	s.Prefix = "🌊 Searching for the anime from an image: "
	s.FinalMSG = color.GreenString("✔️  Found!\n\n")

	go catchInterrupt(s)

	s.Start()

	if !utils.IsFileExists(animeFile) {
		log.Fatal("Invalid file path")
	}

	imageFile, error := os.Open(animeFile)
	if error != nil {
		log.Fatalln(error)
	}

	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	part, _ := writer.CreateFormFile("image", filepath.Base(animeFile))

	_, error = io.Copy(part, imageFile)
	if error != nil {
		log.Fatalln(error)
	}

	error = writer.Close()
	if error != nil {
		log.Fatalln(error)
	}

	resp, error := http.Post(searchURL, writer.FormDataContentType(), payload)
	if error != nil {
		log.Fatalln(error)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Bad status code - %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	var animeResp types.Response
	err = json.Unmarshal(content, &animeResp)
	if err != nil {
		log.Fatalln(err)
	}

	s.Stop()

	if pretty {
		versionTable := table.NewWriter()
		versionTable.SetOutputMirror(os.Stdout)
		versionTable.AppendHeader(table.Row{"Info", "Content"})
		versionTable.AppendRows([]table.Row{
			{"📊 Similarity", utils.AnimeSimilarity(fmt.Sprintf("%f", animeResp.Result[0].Similarity))},
			{"🌸 Title Native", animeResp.Result[0].Anilist.Title.Native},
			{"🗽 Title English", animeResp.Result[0].Anilist.Title.English},
			{"🗻 Title Romaji", animeResp.Result[0].Anilist.Title.Romaji},
			{"📺 Episode Number", color.MagentaString(strconv.Itoa(animeResp.Result[0].Episode))},
			{"😈 Is Adult", utils.AnimeIsAdult(animeResp.Result[0].Anilist.IsAdult)},
		})
		versionTable.SetStyle(table.StyleColoredBlueWhiteOnBlack)
		versionTable.Render()
	} else {
		fmt.Println("📊 Similarity: " + utils.AnimeSimilarity(fmt.Sprintf("%f", animeResp.Result[0].Similarity)))
		fmt.Println("🌸 Title Native: " + animeResp.Result[0].Anilist.Title.Native)
		fmt.Println("🗽 Title English: " + animeResp.Result[0].Anilist.Title.English)
		fmt.Println("🗻 Title Romaji: " + animeResp.Result[0].Anilist.Title.Romaji)
		fmt.Println("📺 Episode Number: " + color.MagentaString(strconv.Itoa(animeResp.Result[0].Episode)))
		fmt.Println("😈 Is Adult: " + utils.AnimeIsAdult(animeResp.Result[0].Anilist.IsAdult))
	}
}
