package shared

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/gianged/cdms-takehome/repositories"
	"github.com/gianged/cdms-takehome/services"
	"github.com/xuri/excelize/v2"
)

const maxExpandedWorkbookSize = 256 * 1024 * 1024

func ParseWorkbook(src io.Reader) ([]services.ImportRow, error) {
	book, err := excelize.OpenReader(src, excelize.Options{
		UnzipSizeLimit: maxExpandedWorkbookSize,
		RawCellValue:   true,
	})
	if book != nil {
		defer book.Close()
	}
	if err != nil {
		return nil, fmt.Errorf("Open workbook: %w", err)
	}

	sheet := book.GetSheetName(0)
	if sheet == "" {
		return nil, fmt.Errorf("Workbook have no sheets")
	}

	// Row iterate
	rows, err := book.Rows(sheet)
	if err != nil {
		return nil, fmt.Errorf("Read worksheet %q: %w", sheet, err)
	}
	defer rows.Close()

	// moving to the first row (header)
	if !rows.Next() {
		return nil, fmt.Errorf("Worksheet has no header")
	}

	// read the header cells
	header, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("Read header: %w", err)
	}

	// reading nessesery columns
	columns, err := inventoryColumns(header)
	if err != nil {
		return nil, err
	}

	var items []services.ImportRow
	seen := make(map[string]struct{})

	for rowNumber := 2; rows.Next(); rowNumber++ {
		cells, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("REad row %d: %w", rowNumber, err)
		}

		wb_itemId := strings.TrimSpace(cellAt(cells, columns["item_id"]))
		wb_name := strings.TrimSpace(cellAt(cells, columns["name"]))
		wb_description := strings.TrimSpace(cellAt(cells, columns["description"]))
		wb_quantity := strings.TrimSpace(cellAt(cells, columns["quantity"]))

		if wb_itemId == "" && wb_name == "" && strings.TrimSpace(wb_description) == "" && wb_quantity == "" {
			continue
		}
		if wb_itemId == "" {
			return nil, fmt.Errorf("Row %d: item_id is required", rowNumber)
		}
		if _, exists := seen[wb_itemId]; exists {
			return nil, fmt.Errorf("Row %d: duplicate item_id %q", rowNumber, wb_itemId)
		}
		if wb_name == "" {
			return nil, fmt.Errorf("Row %d: name is needed", rowNumber)
		}
		quantity, err := strconv.ParseInt(wb_quantity, 10, 32)
		if err != nil || quantity < 0 {
			return nil, fmt.Errorf("Row %d: quantity must be a nonnegative 32-bit interger", rowNumber)
		}

		items = append(items, services.ImportRow{
			ItemId: wb_itemId,
			Fields: repositories.ItemFields{
				Name:        wb_name,
				Description: wb_description,
				Quantity:    int32(quantity),
			},
		})

		// idk why tf Go does not have a HashSet like in Rust LMAO
		seen[wb_itemId] = struct{}{}
	}

	if err := rows.Error(); err != nil {
		return nil, fmt.Errorf("Error at rows: %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("Worksheet has no rows")
	}

	return items, nil
}

func inventoryColumns(header []string) (map[string]int, error) {
	required := []string{"item_id", "name", "description", "quantity"}
	colIndex := make(map[string]int, len(required))

	for index, label := range header {
		name := strings.ToLower(strings.TrimSpace(label))
		if !slices.Contains(required, name) {
			continue
		}
		if _, exists := colIndex[name]; exists {
			return nil, fmt.Errorf("Duplicate column %q", name)
		}
		colIndex[name] = index
	}

	for _, name := range required {
		if _, exists := colIndex[name]; !exists {
			return nil, fmt.Errorf("Missing column %q", name)
		}
	}

	return colIndex, nil
}

func cellAt(cells []string, index int) string {
	if index >= len(cells) {
		return ""
	}
	return cells[index]
}
