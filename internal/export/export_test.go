package export

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ngbcoder/Unseal/internal/db"
)

func TestDeriveDownloadFileName(t *testing.T) {
	cases := []struct {
		title, asin string
		br, sr      int
		want        string
	}{
		{"Pride and Prejudice", "B00ABC", 64, 22050, "Pride and Prejudice_B00ABC_LC_64_22050"},
		{"A Very Long Title That Exceeds Twenty Characters", "ASIN", 0, 0, "A Very Long Title Th_ASIN_LC"},
		{"Hello: World?", "X", 32, 0, "Hello World_X_LC_32"},
	}
	for _, c := range cases {
		got := DeriveDownloadFileName(c.title, c.asin, c.br, c.sr)
		if got != c.want {
			t.Errorf("DeriveDownloadFileName(%q) = %q, want %q", c.title, got, c.want)
		}
	}
}

func TestSkipChapterRule(t *testing.T) {
	// Same title, length within 1500 ms, shorter than 25 s -> skip.
	ch := chapterInput{Title: "Intro", LengthMs: 10000}
	accu := [][]chapterExtract{{{Title: "Intro", Length: 10500}}}
	if !skipChapter(ch, accu) {
		t.Error("expected skip")
	}
	// Different title -> no skip.
	ch2 := chapterInput{Title: "Chapter 1", LengthMs: 10000}
	if skipChapter(ch2, accu) {
		t.Error("unexpected skip")
	}
	// Length diff too large.
	ch3 := chapterInput{Title: "Intro", LengthMs: 10000}
	accu2 := [][]chapterExtract{{{Title: "Intro", Length: 12000}}}
	if skipChapter(ch3, accu2) {
		t.Error("unexpected skip (length diff)")
	}
	// Too long.
	ch4 := chapterInput{Title: "Intro", LengthMs: 30000}
	if skipChapter(ch4, accu) {
		t.Error("unexpected skip (too long)")
	}
}

func TestExportWritesSidecars(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "book.m4b")
	if err := os.WriteFile(src, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	exportDir := filepath.Join(dir, "export")
	exp := NewExporter(exportDir)

	input := &Input{
		Asin:             "B0TEST",
		Title:            "Test Book",
		Sku:              "SKU",
		SkuLite:          "SKULITE",
		RuntimeSeconds:   120,
		Authors:          []string{"Author A"},
		DownloadFileName: filepath.Join(dir, "book"),
		ChapterInfo: &ChapterInfoInput{
			BrandIntroDurationMs: 1000,
			BrandOutroDurationMs: 500,
			RuntimeLengthMs:      120000,
			IsAccurate:           true,
			Chapters: []ChapterInput{
				{Title: "Ch1", LengthMs: 60000, StartOffsetMs: 0},
			},
		},
		Series: []SeriesInput{
			{
				SeriesAsin:  "S1",
				SeriesTitle: "Series One",
				Books: []SeriesBookInput{
					{Asin: "B0TEST", Title: "Test Book", Sku: "SKU", RuntimeSeconds: 120},
				},
				BookNumber: 1,
			},
		},
	}

	exported, err := exp.Export(context.Background(), input, false, nil, nil)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	if exported == "" {
		t.Fatal("expected exported path")
	}

	// content_metadata file
	cmPath := filepath.Join(exportDir, "content_metadata_B0TEST.json")
	data, err := os.ReadFile(cmPath)
	if err != nil {
		t.Fatalf("missing content_metadata: %v", err)
	}
	var cm map[string]any
	if err := json.Unmarshal(data, &cm); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	// product file
	pPath := filepath.Join(exportDir, "B0TEST.json")
	if _, err := os.Stat(pPath); err != nil {
		t.Fatalf("missing product file: %v", err)
	}

	// series file
	sPath := filepath.Join(exportDir, "series_titles_S1.json")
	if _, err := os.Stat(sPath); err != nil {
		t.Fatalf("missing series file: %v", err)
	}

	// aax file
	if _, err := os.Stat(exported); err != nil {
		t.Fatalf("missing aax file: %v", err)
	}

	// exported state recorded? Not in db here.
	_ = db.StateExported
}

func TestSeriesOrdering(t *testing.T) {
	books := []SeriesBookInput{
		{Asin: "A", BookNumber: 2, SubNumber: 0, Sort: 0},
		{Asin: "B", BookNumber: 1, SubNumber: 1, Sort: 0},
		{Asin: "C", BookNumber: 1, SubNumber: 0, Sort: 0},
	}
	// Use Sort preference when present: set sort values.
	books2 := []SeriesBookInput{
		{Asin: "A", Sort: 3},
		{Asin: "B", Sort: 1},
		{Asin: "C", Sort: 2},
	}
	sortBooks(books2, func(a, b SeriesBookInput) bool { return a.Sort < b.Sort })
	if books2[0].Asin != "B" || books2[1].Asin != "C" || books2[2].Asin != "A" {
		t.Errorf("sort order wrong: %v", books2)
	}
	// BookNumber/SubNumber
	sortBooks(books, func(a, b SeriesBookInput) bool {
		if a.BookNumber != b.BookNumber {
			return a.BookNumber < b.BookNumber
		}
		return a.SubNumber < b.SubNumber
	})
	if books[0].Asin != "C" || books[1].Asin != "B" || books[2].Asin != "A" {
		t.Errorf("booknumber order wrong: %v", books)
	}
}

func TestSeriesSidecarWrittenOnce(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "book.m4b")
	os.WriteFile(src, []byte("audio"), 0o644)
	exportDir := filepath.Join(dir, "export")
	exp := NewExporter(exportDir)
	exp.ResetAccuChapters()

	input := &Input{
		Asin:             "B0TEST2",
		Title:            "Test Book 2",
		DownloadFileName: filepath.Join(dir, "book"),
		Series: []SeriesInput{
			{SeriesAsin: "S2", SeriesTitle: "Series Two", Books: []SeriesBookInput{{Asin: "B0TEST2", Title: "Test Book 2"}}},
		},
	}
	// first part
	_, err := exp.Export(context.Background(), input, false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// second part, skipSeries true
	input2 := *input
	input2.Asin = "B0TEST3"
	input2.DownloadFileName = filepath.Join(dir, "book2")
	os.WriteFile(filepath.Join(dir, "book2.m4b"), []byte("audio2"), 0o644)
	_, err = exp.Export(context.Background(), &input2, true, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// series file still exists
	if _, err := os.Stat(filepath.Join(exportDir, "series_titles_S2.json")); err != nil {
		t.Fatal(err)
	}
}
