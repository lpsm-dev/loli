package trace

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/fatih/color"
	"github.com/jedib0t/go-pretty/table"
	"github.com/lpsm-dev/loli/internal/consts"
	log "github.com/lpsm-dev/loli/internal/log"
	"github.com/lpsm-dev/loli/internal/types"
)

// SearchUsage function
func SearchUsage(pretty bool) {
	searchURL := consts.TraceMoeUsage
	log.Infoln(searchURL)

	resp, error := http.Get(searchURL)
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

	var usageResp types.UsageTraceMoe
	err = json.Unmarshal(content, &usageResp)
	if err != nil {
		log.Fatalln(err)
	}

	if pretty {
		versionTable := table.NewWriter()
		versionTable.SetOutputMirror(os.Stdout)
		versionTable.AppendHeader(table.Row{"Info", "Content"})
		versionTable.AppendRows([]table.Row{
			{"💻 IP", usageResp.ID},
			{"🧾 Priority", strconv.Itoa(usageResp.Priority)},
			{"📚 Concurrency", strconv.Itoa(usageResp.Concurrency)},
			{"📂 Quota", strconv.Itoa(usageResp.Quota)},
			{"📍 QuotaUsed", color.MagentaString(strconv.Itoa(usageResp.QuotaUsed))},
		})
		versionTable.SetStyle(table.StyleColoredBlueWhiteOnBlack)
		versionTable.Render()
	} else {
		fmt.Println("💻 IP: " + usageResp.ID)
		fmt.Println("🧾 Priority: " + strconv.Itoa(usageResp.Priority))
		fmt.Println("📚 Concurrency: " + strconv.Itoa(usageResp.Concurrency))
		fmt.Println("📂 Quota: " + strconv.Itoa(usageResp.Quota))
		fmt.Println("📍 QuotaUsed: " + color.MagentaString(strconv.Itoa(usageResp.QuotaUsed)))
	}
}
