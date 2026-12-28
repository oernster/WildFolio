// Command packguide makes the guide built into the app from the list of
// species in species\ and what GBIF, Kew's checklist of plants, the Plant Atlas
// and Wikipedia publish (REQUIREMENTS.md C-7 and 3.4):
//
//	go run ./cmd/packguide
//
// It writes internal/infrastructure/guide/data, species\pictures.json and
// SOURCES.md, stopping at the first thing wrong. Answers from the sources are
// kept in build/sources: delete that folder to count afresh.
//
//	go run ./cmd/packguide -article "Common frog"
//
// prints the sentences of an article with its revision, its picture and the
// picture's credits, for writing a species into the list.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/answers"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/wikipedia"
	"remarkablepro-common/ui/canvas"

	"wildfolio"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/infrastructure/sources"
)

const (
	target  = "internal/infrastructure/guide"
	kept    = "build/sources"
	lists   = "species"
	credits = "SOURCES.md"
	// most is more than the Plant Atlas's file holds.
	most = 1 << 24
)

// rules are the pace each source is asked at. A computer asking once for a
// list can go faster than the tablet does.
var rules = pace.Rules{Gap: 300 * time.Millisecond, Limit: time.Minute, Patience: time.Minute, Rest: time.Minute}

func main() {
	title := flag.String("article", "", "the article whose sentences to print")
	flag.Parse()
	if err := run(context.Background(), *title); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, title string) error {
	paced := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, wildfolio.Agent())
	client := func(kind string) *http.Client {
		return &http.Client{Transport: answers.Kept{Folder: kept, Next: paced.Client(kind).Transport}}
	}
	wiki := wikipedia.New(client(wikipedia.Kind), wikipedia.API, log.Default())
	if title != "" {
		return wikipedia.Tell(ctx, os.Stdout, wiki, title)
	}
	plants, err := plantMonths(ctx, client(""))
	if err != nil {
		return err
	}
	return pack(ctx, sources.Maker{
		GBIF: sources.NewGBIF(client(wikipedia.Kind), sources.GBIFAPI), Articles: wiki,
		Pictures: freepicture.Maker{Images: picture.New(client("image/")), Room: sources.PictureRoom, Within: canvas.Whole, Quality: sources.PictureQuality},
		Plants:   plants,
	})
}

func plantMonths(ctx context.Context, client *http.Client) (map[string]sources.PlantMonths, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sources.PlantAtlas, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, most))
	if err != nil {
		return nil, err
	}
	return sources.ReadPlants(body, sources.PlantAtlasSum)
}

func pack(ctx context.Context, m sources.Maker) error {
	from, err := sources.ReadLists(os.DirFS(lists))
	if err != nil {
		return err
	}
	g, pictures, files, err := m.Guide(ctx, from)
	if err != nil {
		return err
	}
	size := 0
	for _, p := range pictures {
		size += len(p)
	}
	fmt.Printf("%d species, %d bytes of pictures\n", len(pictures), size)
	if err := guide.Write(target, g, pictures); err != nil {
		return err
	}
	names, err := json.MarshalIndent(files, "", " ")
	if err != nil {
		return err
	}
	if err := atomic.Write(filepath.Join(lists, sources.FilesList), append(names, '\n')); err != nil {
		return err
	}
	const readable = 0o644
	return os.WriteFile(credits, []byte(sources.Credits(g, files)), readable)
}
