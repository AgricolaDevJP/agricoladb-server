package initdb

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/AgricolaDevJP/agricoladb-server/internal/oauthgoogle"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

var masterdataFiles = map[string]string{
	"card_ancestors":      "agricoladb-master - card_ancestors.csv",
	"card_special_colors": "agricoladb-master - card_special_colors.csv",
	"card_types":          "agricoladb-master - card_types.csv",
	"cards":               "agricoladb-master - cards.csv",
	"decks":               "agricoladb-master - decks.csv",
	"product_cards":       "agricoladb-master - product_cards.csv",
	"products":            "agricoladb-master - products.csv",
	"revisions":           "agricoladb-master - revisions.csv",
}

const spreadsheetID = "1eqT968BcZLdOCiSCN9Pulcs7MhexrDiJ05H21xeHMNU"

type MasterdataImporter struct {
	sheetsService *sheets.Service
	tempFiles     map[string]string
	directory     string
}

func NewMasterdataImporter(ctx context.Context, manager *oauthgoogle.Manager) (*MasterdataImporter, error) {
	client, err := manager.Client(ctx)
	if err != nil {
		return nil, err
	}
	sheetsService, err := sheets.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, err
	}
	_, filename, _, _ := runtime.Caller(0)
	directory := filepath.Join(filepath.Dir(filename), "masterdata/")
	return &MasterdataImporter{
		sheetsService: sheetsService,
		tempFiles:     make(map[string]string, len(masterdataFiles)),
		directory:     directory,
	}, nil
}

func (i *MasterdataImporter) Import(ctx context.Context) (err error) {
	tempDir, err := os.MkdirTemp(i.directory, ".tmp-*")
	if err != nil {
		return err
	}

	defer func() {
		if err2 := os.RemoveAll(tempDir); err2 != nil {
			err = errors.Join(err, err2)
		}
	}()

	for sheetName, fileName := range masterdataFiles {
		records, err := i.downloadSheet(ctx, sheetName)
		if err != nil {
			return err
		}
		tempPath, err := i.writeCSVToTemp(tempDir, fileName, records)
		if err != nil {
			return err
		}
		i.tempFiles[fileName] = tempPath
	}

	for fileName, tempPath := range i.tempFiles {
		filePath := filepath.Join(i.directory, fileName)
		err := os.Rename(tempPath, filePath)
		if err != nil {
			return err
		}
	}

	return nil
}

func (i *MasterdataImporter) downloadSheet(ctx context.Context, sheetName string) ([][]string, error) {
	resp, err := i.sheetsService.Spreadsheets.Values.Get(spreadsheetID, sheetName).Context(ctx).Do()
	if err != nil {
		return nil, err
	}
	records := make([][]string, len(resp.Values))
	for i, row := range resp.Values {
		records[i] = make([]string, len(row))
		for j, value := range row {
			records[i][j] = fmt.Sprint(value)
		}
	}
	return records, nil
}

func (i *MasterdataImporter) writeCSVToTemp(tempDir string, fileName string, records [][]string) (tempPath string, err error) {
	tempFileName := "." + fileName + ".*.tmp"
	temp, err := os.CreateTemp(tempDir, tempFileName)
	if err != nil {
		return
	}
	defer func() {
		_ = temp.Close()
	}()
	tempPath = temp.Name()

	writer := csv.NewWriter(temp)
	writer.UseCRLF = false

	if err = writer.WriteAll(records); err != nil {
		return
	}

	writer.Flush()
	if err = writer.Error(); err != nil {
		return
	}

	if err = temp.Sync(); err != nil {
		return
	}
	return tempPath, nil
}
