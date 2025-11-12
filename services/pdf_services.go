package services

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"strings"
	"suporte-ti/models"

	"github.com/jung-kurt/gofpdf"
)

// GeneratePDF - Gera PDF bonito e profissional
func GeneratePDF(w http.ResponseWriter, asset models.FichaData) error {
	log.Printf("📄 GENERATE-PDF: Gerando PDF para: %s", asset.AssetTag)

	// Criar novo PDF com configurações mais simples
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	
	// REMOVER configurações de fonte UTF-8 problemáticas
	// Usar apenas fontes built-in para evitar o erro
	
	pdf.SetHeaderFunc(func() {
		// Cabeçalho com gradiente simulado
		pdf.SetFillColor(41, 128, 185) // Azul
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Arial", "B", 16)
		pdf.CellFormat(0, 15, "SISTEMA DE SUPORTE TECNICO", "", 0, "C", true, 0, "")
		pdf.Ln(20)
	})

	pdf.AddPage()

	// Título principal
	pdf.SetTextColor(44, 62, 80)
	pdf.SetFont("Arial", "B", 20)
	pdf.CellFormat(0, 12, "FICHA TECNICA DE EQUIPAMENTO", "", 0, "C", false, 0, "")
	pdf.Ln(15)

	// Cabeçalho da seção de identificação
	drawSectionHeader(pdf, "IDENTIFICACAO DO EQUIPAMENTO")

	// Grid de informações principais
	createInfoGrid(pdf, [][]string{
		{"Asset Tag", asset.AssetTag, "Modelo", asset.Model},
		{"Nome do Equipamento", removeAccents(asset.Name), "N de Serie", asset.Serial},
		{"Localizacao", removeAccents(asset.Location), "Usuario", removeAccents(asset.AssignedTo)},
		{"Status", asset.Status, "Patrimonio", asset.PatrimonioPrefeitura},
	})

	// Seção de especificações técnicas
	if hasTechnicalSpecs(asset) {
		drawSectionHeader(pdf, "ESPECIFICACOES TECNICAS")
		createTechnicalSpecsTable(pdf, asset)
	}

	// Seção de informações adicionais
	drawSectionHeader(pdf, "INFORMACOES ADICIONAIS")
	
	createInfoGrid(pdf, [][]string{
		{"Fabricante", removeAccents(asset.Manufacturer), "Categoria", removeAccents(asset.Category)},
		{"Fornecedor", removeAccents(asset.Supplier), "Empresa", removeAccents(asset.Company)},
		{"Data de Aquisicao", formatDate(asset.PurchaseDate), "Garantia", formatDate(asset.WarrantyExpires)},
	})

	// Seção de observações
	if asset.Notes != "" {
		drawSectionHeader(pdf, "OBSERVACOES")
		createTextBox(pdf, removeAccents(asset.Notes), 12)
	}

	// Rodapé profissional
	createFooter(pdf, asset.EntryDate)

	// Gerar PDF em memória com tratamento de erro
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		log.Printf("❌ ERRO ao gerar PDF: %v", err)
		return fmt.Errorf("erro ao gerar PDF: %v", err)
	}

	pdfBytes := buf.Bytes()

	// Configurar headers e enviar PDF
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=Ficha_Tecnica_%s.pdf", asset.AssetTag))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))

	_, err = w.Write(pdfBytes)
	if err != nil {
		log.Printf("❌ ERRO ao enviar PDF: %v", err)
		return err
	}

	log.Printf("✅ PDF gerado com sucesso para: %s", asset.AssetTag)
	return nil
}

// GeneratePDFFicha - Gera PDF bonito para ficha de atendimento
func GeneratePDFFicha(w http.ResponseWriter, ficha models.FichaSuporte) error {
	log.Printf("📄 GENERATE-PDF-FICHA: Gerando PDF para ficha ID: %d", ficha.ID)

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	
	// Cabeçalho
	pdf.SetHeaderFunc(func() {
		pdf.SetFillColor(39, 174, 96) // Verde
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Arial", "B", 16)
		pdf.CellFormat(0, 15, "FICHA DE ATENDIMENTO TECNICO", "", 0, "C", true, 0, "")
		pdf.Ln(20)
	})

	pdf.AddPage()

	// Título principal
	pdf.SetTextColor(44, 62, 80)
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, fmt.Sprintf("ATENDIMENTO #%04d", ficha.ID), "", 0, "C", false, 0, "")
	pdf.Ln(12)
	
	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(127, 140, 141)
	pdf.CellFormat(0, 8, fmt.Sprintf("Data de abertura: %s", ficha.DataAbertura.Format("02/01/2006 as 15:04")), "", 0, "C", false, 0, "")
	pdf.Ln(15)

	// Informações do Equipamento
	drawSectionHeader(pdf, "EQUIPAMENTO ATENDIDO")
	
	createInfoGrid(pdf, [][]string{
		{"Asset Tag", ficha.AssetTag, "Patrimonio", ficha.PatrimonioPrefeitura},
		{"Nome do Equipamento", removeAccents(ficha.NomeEquipamento), "Modelo", ficha.Modelo},
		{"Localizacao", removeAccents(ficha.Localizacao), "Usuario", removeAccents(ficha.Usuario)},
	})

	// Informações do Atendimento
	drawSectionHeader(pdf, "INFORMACOES DO ATENDIMENTO")
	
	createInfoGrid(pdf, [][]string{
		{"Tecnico Responsavel", removeAccents(ficha.Tecnico), "Tipo de Atendimento", strings.Title(ficha.TipoAtendimento)},
		{"Prioridade", getPriorityBadge(ficha.Prioridade), "Status", getStatusBadge(ficha.Status)},
	})

	// Descrição do Problema
	drawSectionHeader(pdf, "DESCRICAO DO PROBLEMA")
	createTextBox(pdf, removeAccents(ficha.DescricaoProblema), 12)

	// Sintomas (se disponível)
	if ficha.Sintomas != "" {
		drawSectionHeader(pdf, "SINTOMAS OBSERVADOS")
		createTextBox(pdf, removeAccents(ficha.Sintomas), 10)
	}

	// Ações Realizadas
	drawSectionHeader(pdf, "ACOES REALIZADAS")
	createTextBox(pdf, removeAccents(ficha.AcoesRealizadas), 12)

	// Solução Implementada (se disponível)
	if ficha.SolucaoImplementada != "" {
		drawSectionHeader(pdf, "SOLUCAO IMPLEMENTADA")
		createTextBox(pdf, removeAccents(ficha.SolucaoImplementada), 10)
	}

	// Peças Utilizadas (se disponível)
	if ficha.PecasUtilizadas != "" {
		drawSectionHeader(pdf, "PECAS UTILIZADAS")
		createTextBox(pdf, removeAccents(ficha.PecasUtilizadas), 10)
	}

	// Observações (se disponível)
	if ficha.Observacoes != "" {
		drawSectionHeader(pdf, "OBSERVACOES FINAIS")
		createTextBox(pdf, removeAccents(ficha.Observacoes), 10)
	}

	// Data de fechamento (se disponível)
	if ficha.DataFechamento.Valid {
		drawSectionHeader(pdf, "ENCERRAMENTO")
		pdf.SetFont("Arial", "", 11)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(0, 8, fmt.Sprintf("Atendimento finalizado em: %s", ficha.DataFechamento.Time.Format("02/01/2006 as 15:04")), "", 0, "L", false, 0, "")
		pdf.Ln(10)
	}

	// Rodapé
	createServiceFooter(pdf)

	// Gerar PDF em memória
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		log.Printf("❌ ERRO ao gerar PDF da ficha: %v", err)
		return fmt.Errorf("erro ao gerar PDF da ficha: %v", err)
	}

	pdfBytes := buf.Bytes()

	// Configurar headers e enviar PDF
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=Ficha_Atendimento_%04d.pdf", ficha.ID))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))

	_, err = w.Write(pdfBytes)
	if err != nil {
		log.Printf("❌ ERRO ao enviar PDF da ficha: %v", err)
		return err
	}

	log.Printf("✅ PDF de ficha gerado com sucesso para ID: %d", ficha.ID)
	return nil
}

// ===== FUNÇÕES AUXILIARES =====

// removeAccents - Remove acentos para evitar problemas com encoding
func removeAccents(text string) string {
	if text == "" {
		return ""
	}
	
	accents := map[rune]rune{
		'á': 'a', 'à': 'a', 'ã': 'a', 'â': 'a', 'ä': 'a',
		'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
		'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
		'ó': 'o', 'ò': 'o', 'õ': 'o', 'ô': 'o', 'ö': 'o',
		'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
		'ç': 'c',
		'Á': 'A', 'À': 'A', 'Ã': 'A', 'Â': 'A', 'Ä': 'A',
		'É': 'E', 'È': 'E', 'Ê': 'E', 'Ë': 'E',
		'Í': 'I', 'Ì': 'I', 'Î': 'I', 'Ï': 'I',
		'Ó': 'O', 'Ò': 'O', 'Õ': 'O', 'Ô': 'O', 'Ö': 'O',
		'Ú': 'U', 'Ù': 'U', 'Û': 'U', 'Ü': 'U',
		'Ç': 'C',
	}
	
	var result strings.Builder
	for _, char := range text {
		if replacement, exists := accents[char]; exists {
			result.WriteRune(replacement)
		} else {
			result.WriteRune(char)
		}
	}
	return result.String()
}

// drawSectionHeader - Cria cabeçalho de seção estilizado
func drawSectionHeader(pdf *gofpdf.Fpdf, title string) {
	pdf.SetFillColor(236, 240, 241)
	pdf.SetTextColor(52, 73, 94)
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 8, title, "", 0, "L", true, 0, "")
	pdf.Ln(10)
}

// createInfoGrid - Cria grid de informações organizado
func createInfoGrid(pdf *gofpdf.Fpdf, rows [][]string) {
	pdf.SetFont("Arial", "", 10)
	
	for _, row := range rows {
		if len(row) >= 4 {
			// Label 1
			pdf.SetTextColor(127, 140, 141)
			pdf.SetFont("Arial", "B", 10)
			pdf.CellFormat(45, 7, row[0]+":", "", 0, "L", false, 0, "")
			
			// Value 1
			pdf.SetTextColor(0, 0, 0)
			pdf.SetFont("Arial", "", 10)
			pdf.CellFormat(45, 7, limitText(row[1], 25), "", 0, "L", false, 0, "")
			
			// Label 2
			pdf.SetTextColor(127, 140, 141)
			pdf.SetFont("Arial", "B", 10)
			pdf.CellFormat(45, 7, row[2]+":", "", 0, "L", false, 0, "")
			
			// Value 2
			pdf.SetTextColor(0, 0, 0)
			pdf.SetFont("Arial", "", 10)
			pdf.CellFormat(0, 7, limitText(row[3], 25), "", 0, "L", false, 0, "")
		}
		pdf.Ln(7)
	}
	pdf.Ln(5)
}

// createTechnicalSpecsTable - Cria tabela de especificações técnicas
func createTechnicalSpecsTable(pdf *gofpdf.Fpdf, asset models.FichaData) {
	specs := []struct {
		name  string
		value string
	}{
		{"MAC Address", asset.MAC},
		{"Processador", removeAccents(asset.Processador)},
		{"Memoria RAM", asset.RAM},
		{"Armazenamento", removeAccents(asset.Armazenamento)},
		{"Sistema Operacional", removeAccents(asset.SistemaOperacional)},
		{"Placa de Video", removeAccents(asset.PlacaDeVideo)},
		{"Fonte de Alimentacao", removeAccents(asset.FonteDeAlimentacao)},
	}

	pdf.SetFont("Arial", "", 10)
	
	for _, spec := range specs {
		if spec.value != "" {
			// Nome
			pdf.SetTextColor(127, 140, 141)
			pdf.SetFont("Arial", "B", 10)
			pdf.CellFormat(60, 7, spec.name+":", "", 0, "L", false, 0, "")
			
			// Valor
			pdf.SetTextColor(0, 0, 0)
			pdf.SetFont("Arial", "", 10)
			pdf.CellFormat(0, 7, limitText(spec.value, 40), "", 0, "L", false, 0, "")
			pdf.Ln(7)
		}
	}
	pdf.Ln(8)
}

// createTextBox - Cria caixa de texto estilizada
func createTextBox(pdf *gofpdf.Fpdf, text string, margin float64) {
	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(0, 0, 0)
	
	// Caixa com borda e fundo
	pdf.SetFillColor(249, 249, 249)
	pdf.SetDrawColor(220, 220, 220)
	
	y := pdf.GetY()
	textWidth := 180.0
	lines := pdf.SplitText(text, textWidth)
	lineHeight := 5.0
	boxHeight := float64(len(lines)) * lineHeight + 10
	
	// Desenhar caixa
	pdf.Rect(15, y, textWidth, boxHeight, "FD")
	
	// Escrever texto dentro da caixa
	pdf.SetXY(20, y+5)
	for _, line := range lines {
		pdf.CellFormat(textWidth-10, lineHeight, line, "", 0, "L", false, 0, "")
		pdf.Ln(lineHeight)
	}
	
	pdf.SetY(y + boxHeight + margin)
}

// createFooter - Cria rodapé profissional para ficha técnica
func createFooter(pdf *gofpdf.Fpdf, entryDate string) {
	pdf.SetY(-25)
	pdf.SetTextColor(127, 140, 141)
	pdf.SetFont("Arial", "I", 8)
	
	pdf.SetDrawColor(220, 220, 220)
	pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
	pdf.Ln(5)
	
	pdf.CellFormat(0, 4, "Sistema de Suporte Tecnico - Documento gerado automaticamente", "", 0, "C", false, 0, "")
	pdf.Ln(4)
	pdf.CellFormat(0, 4, fmt.Sprintf("Gerado em: %s", entryDate), "", 0, "C", false, 0, "")
}

// createServiceFooter - Cria rodapé para ficha de atendimento
func createServiceFooter(pdf *gofpdf.Fpdf) {
	pdf.SetY(-25)
	pdf.SetTextColor(127, 140, 141)
	pdf.SetFont("Arial", "I", 8)
	
	pdf.SetDrawColor(220, 220, 220)
	pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
	pdf.Ln(5)
	
	pdf.CellFormat(0, 4, "Ficha de Atendimento Tecnico - Sistema de Suporte", "", 0, "C", false, 0, "")
	pdf.Ln(4)
	pdf.CellFormat(0, 4, "Para duvidas ou mais informacoes, entre em contato com o suporte tecnico", "", 0, "C", false, 0, "")
}

// ===== FUNÇÕES UTILITÁRIAS =====

// hasTechnicalSpecs - Verifica se há especificações técnicas
func hasTechnicalSpecs(asset models.FichaData) bool {
	return asset.MAC != "" || asset.Processador != "" || asset.RAM != "" || 
	       asset.Armazenamento != "" || asset.SistemaOperacional != "" || 
	       asset.PlacaDeVideo != "" || asset.FonteDeAlimentacao != ""
}

// limitText - Limita o tamanho do texto
func limitText(text string, maxLength int) string {
	if len(text) > maxLength {
		return text[:maxLength-3] + "..."
	}
	return text
}

// formatDate - Formata data
func formatDate(date string) string {
	if date == "" {
		return "N/A"
	}
	return date
}

// getPriorityBadge - Retorna badge de prioridade formatado
func getPriorityBadge(priority string) string {
	switch priority {
	case "baixa":
		return "Baixa"
	case "media":
		return "Media"
	case "alta":
		return "Alta"
	case "critica":
		return "Critica"
	default:
		return priority
	}
}

// getStatusBadge - Retorna badge de status formatado
func getStatusBadge(status string) string {
	switch status {
	case "aberto":
		return "Aberto"
	case "em_andamento":
		return "Em Andamento"
	case "resolvido":
		return "Resolvido"
	case "fechado":
		return "Fechado"
	default:
		return status
	}
}