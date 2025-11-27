package main

import (
	"bytes"
	"fmt"
	"time"
)

// generatePDFReport генерирует PDF отчет по списку ID проверок
func generatePDFReport(ids []int) ([]byte, error) {
	storeMutex.RLock()
	defer storeMutex.RUnlock()

	var buffer bytes.Buffer

	// Заголовок PDF (в реальной реализации здесь был бы код с использованием PDF-библиотек)
	buffer.WriteString("%PDF-1.4\n")
	buffer.WriteString("1 0 obj\n")
	buffer.WriteString("<< /Type /Catalog /Pages 2 0 R >>\n")
	buffer.WriteString("endobj\n")
	buffer.WriteString("2 0 obj\n")
	buffer.WriteString("<< /Type /Pages /Kids [3 0 R] /Count 1 >>\n")
	buffer.WriteString("endobj\n")
	buffer.WriteString("3 0 obj\n")
	buffer.WriteString("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>\n")
	buffer.WriteString("endobj\n")
	buffer.WriteString("4 0 obj\n")
	buffer.WriteString("<< /Length 50 >>\n")
	buffer.WriteString("stream\n")

	// Добавляем содержимое отчета
	buffer.WriteString("BT\n/F1 12 Tf\n72 720 Td\n")
	buffer.WriteString("(Отчет о проверке ссылок) Tj\n")
	buffer.WriteString("T*\n")
	buffer.WriteString(fmt.Sprintf("(Дата генерации: %s) Tj\n", time.Now().Format("2006-01-02 15:04:05")))
	buffer.WriteString("T*\n")
	buffer.WriteString("T*\n")

	// Для каждого ID из списка добавляем информацию
	for _, id := range ids {
		if result, exists := resultsStore[id]; exists {
			buffer.WriteString(fmt.Sprintf("(Набор ссылок #%d) Tj\n", id))
			buffer.WriteString("T*\n")

			for url, status := range result.Links {
				buffer.WriteString(fmt.Sprintf("(%s: %s) Tj\n", url, status))
				buffer.WriteString("T*\n")
			}

			buffer.WriteString("T*\n")
		}
	}

	buffer.WriteString("ET\n")
	buffer.WriteString("endstream\n")
	buffer.WriteString("endobj\n")
	buffer.WriteString("xref\n")
	buffer.WriteString("0 5\n")
	buffer.WriteString("0000000000 65535 f \n")
	buffer.WriteString("0000000010 00000 n \n")
	buffer.WriteString("0000000053 00000 n \n")
	buffer.WriteString("0000000114 00000 n \n")
	buffer.WriteString("0000000200 00000 n \n")
	buffer.WriteString("trailer\n")
	buffer.WriteString("<< /Size 5 /Root 1 0 R >>\n")
	buffer.WriteString("startxref\n")
	buffer.WriteString("350\n")
	buffer.WriteString("%%EOF")

	return buffer.Bytes(), nil
}
