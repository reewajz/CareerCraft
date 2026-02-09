package services

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ParserService struct{}

func NewParserService() *ParserService {
	return &ParserService{}
}

// ParseFile extracts text from PDF or DOCX files
func (s *ParserService) ParseFile(file *multipart.FileHeader) (string, error) {
	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Determine file type
	ext := strings.ToLower(filepath.Ext(file.Filename))

	// Create temp file
	tmpFile, err := os.CreateTemp("", "resume-*"+ext)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// Copy content to temp file
	if _, err := io.Copy(tmpFile, src); err != nil {
		return "", fmt.Errorf("failed to write temp file: %w", err)
	}
	tmpFile.Close()

	switch ext {
	case ".pdf":
		return s.parsePDF(tmpFile.Name())
	case ".docx":
		return s.parseDOCX(tmpFile.Name())
	case ".doc":
		return s.parseDOC(tmpFile.Name())
	case ".txt":
		content, err := os.ReadFile(tmpFile.Name())
		if err != nil {
			return "", fmt.Errorf("failed to read txt file: %w", err)
		}
		return string(content), nil
	default:
		return "", fmt.Errorf("unsupported file type: %s", ext)
	}
}

// parsePDF extracts text from PDF using pdftotext (poppler-utils)
func (s *ParserService) parsePDF(filePath string) (string, error) {
	// Try pdftotext first (requires poppler-utils)
	cmd := exec.Command("pdftotext", "-layout", filePath, "-")
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Fallback: try with Python's pypdf
		return s.parsePDFWithPython(filePath)
	}

	text := out.String()
	if strings.TrimSpace(text) == "" {
		// Try OCR fallback for scanned PDFs
		return s.parsePDFWithOCR(filePath)
	}

	return text, nil
}

// parsePDFWithPython uses Python's pypdf as a fallback
func (s *ParserService) parsePDFWithPython(filePath string) (string, error) {
	pythonScript := `
import sys
try:
    from pypdf import PdfReader
except ImportError:
    from PyPDF2 import PdfReader

reader = PdfReader(sys.argv[1])
text = ""
for page in reader.pages:
    text += page.extract_text() or ""
print(text)
`
	cmd := exec.Command("python3", "-c", pythonScript, filePath)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to parse PDF: %v, stderr: %s", err, stderr.String())
	}

	return out.String(), nil
}

// parsePDFWithOCR uses tesseract for scanned PDFs
func (s *ParserService) parsePDFWithOCR(filePath string) (string, error) {
	// Convert PDF to images and OCR
	// This is a simplified version - in production, you'd use a proper pipeline
	cmd := exec.Command("sh", "-c", fmt.Sprintf(
		"pdftoppm -png '%s' /tmp/pdf_page && tesseract /tmp/pdf_page-1.png stdout 2>/dev/null",
		filePath,
	))
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("OCR extraction failed: %w", err)
	}

	return out.String(), nil
}

// parseDOCX extracts text from DOCX files
func (s *ParserService) parseDOCX(filePath string) (string, error) {
	// Use Python's python-docx as it's more reliable
	pythonScript := `
import sys
from docx import Document

doc = Document(sys.argv[1])
text = []
for para in doc.paragraphs:
    text.append(para.text)
for table in doc.tables:
    for row in table.rows:
        for cell in row.cells:
            text.append(cell.text)
print('\n'.join(text))
`
	cmd := exec.Command("python3", "-c", pythonScript, filePath)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Fallback: try unzip method
		return s.parseDOCXWithUnzip(filePath)
	}

	return out.String(), nil
}

// parseDOCXWithUnzip extracts text by unzipping DOCX and parsing XML
func (s *ParserService) parseDOCXWithUnzip(filePath string) (string, error) {
	// DOCX is a ZIP file containing XML
	cmd := exec.Command("sh", "-c", fmt.Sprintf(
		"unzip -p '%s' word/document.xml | sed -e 's/<[^>]*>//g' | tr -s '[:space:]'",
		filePath,
	))
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to parse DOCX: %w", err)
	}

	return out.String(), nil
}

// parseDOC extracts text from old DOC files
func (s *ParserService) parseDOC(filePath string) (string, error) {
	// Try antiword first
	cmd := exec.Command("antiword", filePath)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		// Fallback: try catdoc
		cmd = exec.Command("catdoc", filePath)
		out.Reset()
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("failed to parse DOC: %w", err)
		}
	}

	return out.String(), nil
}

// ParseText validates and cleans raw text input
func (s *ParserService) ParseText(text string) (string, error) {
	// Clean and normalize text
	text = strings.TrimSpace(text)
	if len(text) < 50 {
		return "", fmt.Errorf("text too short - please provide more content")
	}
	if len(text) > 100000 {
		return "", fmt.Errorf("text too long - please limit to 100,000 characters")
	}
	return text, nil
}
