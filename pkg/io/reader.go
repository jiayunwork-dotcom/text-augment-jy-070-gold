package io

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"strings"
)

type DataItem struct {
	Text     string                 `json:"text"`
	Label    string                 `json:"label,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type DataReader interface {
	Read() (*DataItem, error)
	Close() error
}

type StreamReader struct {
	Format    string
	TextCol   string
	LabelCol  string
	HasHeader bool
	file      *os.File
	scanner   *bufio.Scanner
	csvReader *csv.Reader
	header    []string
	decoder   *json.Decoder
}

func NewStreamReader(path, format, textCol, labelCol string, hasHeader bool) (*StreamReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	reader := &StreamReader{
		Format:    format,
		TextCol:   textCol,
		LabelCol:  labelCol,
		HasHeader: hasHeader,
		file:      file,
	}

	switch format {
	case "txt":
		reader.scanner = bufio.NewScanner(file)
	case "csv":
		reader.csvReader = csv.NewReader(file)
		if hasHeader {
			header, err := reader.csvReader.Read()
			if err != nil {
				return nil, err
			}
			reader.header = header
		}
	case "json":
		reader.decoder = json.NewDecoder(file)
		_, err := reader.decoder.Token()
		if err != nil {
			return nil, err
		}
	default:
		return nil, nil
	}

	return reader, nil
}

func (r *StreamReader) Read() (*DataItem, error) {
	switch r.Format {
	case "txt":
		return r.readTXT()
	case "csv":
		return r.readCSV()
	case "json":
		return r.readJSON()
	default:
		return nil, nil
	}
}

func (r *StreamReader) readTXT() (*DataItem, error) {
	for r.scanner.Scan() {
		text := strings.TrimSpace(r.scanner.Text())
		if text != "" {
			return &DataItem{Text: text}, nil
		}
	}
	if err := r.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

func (r *StreamReader) readCSV() (*DataItem, error) {
	record, err := r.csvReader.Read()
	if err != nil {
		return nil, err
	}

	item := &DataItem{}

	if r.HasHeader {
		for i, col := range r.header {
			if col == r.TextCol && i < len(record) {
				item.Text = record[i]
			} else if col == r.LabelCol && i < len(record) {
				item.Label = record[i]
			}
		}
	} else {
		if len(record) > 0 {
			item.Text = record[0]
		}
		if len(record) > 1 {
			item.Label = record[1]
		}
	}

	return item, nil
}

func (r *StreamReader) readJSON() (*DataItem, error) {
	if !r.decoder.More() {
		return nil, io.EOF
	}

	var item DataItem
	if err := r.decoder.Decode(&item); err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *StreamReader) Close() error {
	if r.file != nil {
		return r.file.Close()
	}
	return nil
}

type DataWriter interface {
	Write(item *DataItem) error
	WriteAll(items []*DataItem) error
	Close() error
}

type StreamWriter struct {
	Format   string
	TextCol  string
	LabelCol string
	file     *os.File
	writer   *bufio.Writer
	csvWriter *csv.Writer
	encoder   *json.Encoder
	firstItem bool
}

func NewStreamWriter(path, format, textCol, labelCol string) (*StreamWriter, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}

	writer := &StreamWriter{
		Format:    format,
		TextCol:   textCol,
		LabelCol:  labelCol,
		file:      file,
		writer:    bufio.NewWriter(file),
		firstItem: true,
	}

	switch format {
	case "txt":
	case "csv":
		writer.csvWriter = csv.NewWriter(file)
		writer.csvWriter.Write([]string{textCol, labelCol})
	case "json":
		writer.encoder = json.NewEncoder(file)
		writer.writer.WriteString("[\n")
	default:
		return nil, nil
	}

	return writer, nil
}

func (w *StreamWriter) Write(item *DataItem) error {
	switch w.Format {
	case "txt":
		_, err := w.writer.WriteString(item.Text + "\n")
		return err
	case "csv":
		return w.csvWriter.Write([]string{item.Text, item.Label})
	case "json":
		if !w.firstItem {
			w.writer.WriteString(",\n")
		}
		w.firstItem = false
		data, err := json.MarshalIndent(item, "  ", "  ")
		if err != nil {
			return err
		}
		_, err = w.writer.Write(data)
		return err
	default:
		return nil
	}
}

func (w *StreamWriter) WriteAll(items []*DataItem) error {
	for _, item := range items {
		if err := w.Write(item); err != nil {
			return err
		}
	}
	return nil
}

func (w *StreamWriter) Close() error {
	switch w.Format {
	case "csv":
		w.csvWriter.Flush()
	case "json":
		w.writer.WriteString("\n]")
	}
	w.writer.Flush()
	return w.file.Close()
}
