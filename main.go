package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"suporte-ti/database"
	"suporte-ti/handlers"
	"suporte-ti/models"
	"suporte-ti/services"
)

func main() {
	// Inicializar banco de dados
	err := database.InitDB()
	if err != nil {
		log.Fatal("Erro ao conectar com banco de dados:", err)
	}

	// Servir arquivos estáticos (CSS, JS, imagens)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Rotas principais
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/buscar", buscarAssetHandler)
	http.HandleFunc("/gerar-pdf", gerarPDFHandler)
	
	// Rotas do sistema de fichas
	http.HandleFunc("/formulario", handlers.ExibirFormularioFicha)
	http.HandleFunc("/formulario-com-dados", formularioComDadosHandler)
	http.HandleFunc("/salvar-ficha", handlers.SalvarFichaHandler)
	http.HandleFunc("/historico", handlers.HistoricoFichasHandler)
	http.HandleFunc("/buscar-ficha", handlers.BuscarFichaHandler)
	http.HandleFunc("/gerar-pdf-ficha", handlers.GerarPDFFichaHandler)

	// Rota de debug
	http.HandleFunc("/debug", debugHandler)

	log.Println("=== Sistema de Suporte TI Iniciado ===")
	log.Println("URL: http://localhost:8080")
	log.Println("=== Funcionalidades ===")
	log.Println("✅ Busca de equipamentos (Snipe-IT)")
	log.Println("✅ Geração de PDF")
	log.Println("✅ Formulário de fichas online")
	log.Println("✅ Banco de dados MySQL")
	log.Println("✅ Histórico de atendimentos")
	log.Println("✅ PDF de fichas do histórico")
	log.Println("================================")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

// indexHandler - Página inicial com formulário de busca
func indexHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔍 INDEX: Acesso à página inicial")
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Erro ao carregar template: "+err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// buscarAssetHandler - Busca asset no Snipe-IT e retorna JSON
func buscarAssetHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔍 BUSCAR: Iniciando busca")
	
	if r.Method != "POST" {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	identificador := r.FormValue("asset_tag")
	log.Printf("🔍 BUSCAR: Identificador recebido: '%s'", identificador)
	
	if identificador == "" {
		http.Error(w, "Identificador não pode estar vazio", http.StatusBadRequest)
		return
	}

	// Usar o serviço para buscar o asset
	log.Printf("🔍 BUSCAR: Chamando services.GetAsset('%s')", identificador)
	asset, err := services.GetAsset(identificador)
	if err != nil {
		log.Printf("❌ BUSCAR: Erro no services.GetAsset: %v", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	log.Printf("✅ BUSCAR: Sucesso - Asset encontrado: %s", asset.AssetTag)

	// Retornar como JSON
	w.Header().Set("Content-Type", "application/json")
	
	response := map[string]interface{}{
		"success": true,
		"data":    asset,
	}
	
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Erro ao serializar resposta", http.StatusInternalServerError)
		return
	}
	
	w.Write(jsonResponse)
}

// formularioComDadosHandler - Formulário com dados pré-carregados
func formularioComDadosHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("📝 FORMULARIO-COM-DADOS: Iniciando")
	log.Printf("📝 FORMULARIO-COM-DADOS: Método: %s", r.Method)
	
	if r.Method != "POST" {
		log.Printf("❌ FORMULARIO-COM-DADOS: Método não permitido")
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}
	
	var equipamento models.FichaData
	err := json.NewDecoder(r.Body).Decode(&equipamento)
	if err != nil {
		log.Printf("❌ FORMULARIO-COM-DADOS: Erro ao decodificar JSON: %v", err)
		http.Error(w, "Erro ao decodificar dados do equipamento: "+err.Error(), http.StatusBadRequest)
		return
	}
	
	log.Printf("✅ FORMULARIO-COM-DADOS: Dados decodificados - AssetTag: '%s', Name: '%s'", 
		equipamento.AssetTag, equipamento.Name)

	tmpl, err := template.ParseFiles("templates/formulario_ficha.html")
	if err != nil {
		log.Printf("❌ FORMULARIO-COM-DADOS: Erro ao carregar template: %v", err)
		http.Error(w, "Erro ao carregar template do formulário", http.StatusInternalServerError)
		return
	}
	
	data := models.TemplateData{
		Equipamento: equipamento,
		Tecnicos:    []string{"Técnico 1", "Técnico 2", "Técnico 3", "João Silva", "Maria Santos", "Carlos Oliveira"},
	}
	
	log.Printf("✅ FORMULARIO-COM-DADOS: Renderizando formulário para: %s", equipamento.AssetTag)
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Printf("❌ FORMULARIO-COM-DADOS: Erro ao renderizar template: %v", err)
	}
}

// gerarPDFHandler - Gera PDF do asset (versão melhorada)
func gerarPDFHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("📄 GERAR-PDF: Iniciando geração de PDF")
	
	if r.Method != "POST" {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var asset models.FichaData
	var err error

	// Verificar Content-Type para decidir como processar
	contentType := r.Header.Get("Content-Type")
	
	if contentType == "application/json" {
		// Se for JSON, decodificar dados diretamente
		err = json.NewDecoder(r.Body).Decode(&asset)
		if err != nil {
			log.Printf("❌ GERAR-PDF: Erro ao decodificar JSON: %v", err)
			http.Error(w, "Erro ao decodificar dados do equipamento", http.StatusBadRequest)
			return
		}
		log.Printf("✅ GERAR-PDF: Dados recebidos via JSON - AssetTag: '%s'", asset.AssetTag)
	} else {
		// Se for form data, buscar por asset_tag
		identificador := r.FormValue("asset_tag")
		if identificador == "" {
			http.Error(w, "Identificador não pode estar vazio", http.StatusBadRequest)
			return
		}

		log.Printf("📄 GERAR-PDF: Buscando asset: %s", identificador)

		// Buscar asset no Snipe-IT
		asset, err = services.GetAsset(identificador)
		if err != nil {
			log.Printf("❌ GERAR-PDF: Erro ao buscar asset: %v", err)
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.Printf("✅ GERAR-PDF: Asset encontrado via busca: %s", asset.AssetTag)
	}

	// Gerar PDF
	err = services.GeneratePDF(w, asset)
	if err != nil {
		log.Printf("❌ GERAR-PDF: Erro ao gerar PDF: %v", err)
		http.Error(w, "Erro ao gerar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("✅ GERAR-PDF: PDF gerado com sucesso: %s", asset.AssetTag)
}

// debugHandler - Rota para debug
func debugHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("🐛 DEBUG: Acesso à rota de debug")
	
	// Testar busca direta
	assetTag := r.URL.Query().Get("asset_tag")
	if assetTag != "" {
		log.Printf("🐛 DEBUG: Testando busca para: '%s'", assetTag)
		asset, err := services.GetAsset(assetTag)
		if err != nil {
			log.Printf("🐛 DEBUG: Erro na busca: %v", err)
			fmt.Fprintf(w, "❌ ERRO: %v\n", err)
		} else {
			log.Printf("🐛 DEBUG: Busca bem-sucedida: %+v", asset)
			fmt.Fprintf(w, "✅ SUCESSO: AssetTag: %s, Name: %s\n", asset.AssetTag, asset.Name)
		}
	}
	
	fmt.Fprintf(w, `
=== DEBUG ENDPOINT ===
Use ?asset_tag=P00100 para testar a busca

Rotas disponíveis:
- / (Página inicial)
- /buscar (POST - Buscar equipamento)
- /formulario?asset_tag=XXX (Formulário de ficha)
- /formulario-com-dados (POST - Formulário com dados)
- /historico (Histórico de fichas)
- /gerar-pdf (POST - Gerar PDF do equipamento)
- /gerar-pdf-ficha?id=XXX (Gerar PDF da ficha)
- /salvar-ficha (POST - Salvar ficha)
- /buscar-ficha?id=XXX (Buscar ficha por ID)
	`)
}