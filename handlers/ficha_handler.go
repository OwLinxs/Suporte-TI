package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"suporte-ti/database"
	"suporte-ti/models"
	"suporte-ti/services"
	"time"
)

// ExibirFormularioFicha mostra o formulário para preencher a ficha
func ExibirFormularioFicha(w http.ResponseWriter, r *http.Request) {
    assetTag := r.URL.Query().Get("asset_tag")
    
    if assetTag == "" {
        http.Error(w, "Asset Tag não especificado", http.StatusBadRequest)
        return
    }

    // Buscar dados do equipamento usando o serviço
    equipamento, err := services.GetAsset(assetTag)
    if err != nil {
        http.Error(w, "Erro ao buscar equipamento: "+err.Error(), http.StatusNotFound)
        return
    }

    tmpl, err := template.ParseFiles("templates/formulario_ficha.html")
    if err != nil {
        http.Error(w, "Erro ao carregar template: "+err.Error(), http.StatusInternalServerError)
        return
    }

    data := models.TemplateData{
        Equipamento: equipamento,
        Tecnicos:    []string{"Técnico 1", "Técnico 2", "Técnico 3", "João Silva", "Maria Santos"},
    }

    tmpl.Execute(w, data)
}

// SalvarFichaHandler salva a ficha no banco de dados
// handlers/ficha_handler.go

// SalvarFichaHandler salva a ficha no banco de dados
func SalvarFichaHandler(w http.ResponseWriter, r *http.Request ) {
    log.Printf("📝 SALVAR-FICHA: Iniciando salvamento")

    if r.Method != "POST" {
        log.Printf("❌ Método não permitido: %s", r.Method)
        http.Error(w, "Método não permitido", http.StatusMethodNotAllowed )
        return
    }

    err := r.ParseMultipartForm(10 << 20)
    if err != nil {
        log.Printf("❌ Erro ao parsear formulário multipart: %v", err)
        // Retorna um JSON de erro para o frontend
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest )
        json.NewEncoder(w).Encode(map[string]string{"success": "false", "message": "Erro ao processar dados do formulário."})
        return
    }

    log.Printf("📋 Formulário recebido. AssetTag: '%s', Tecnico: '%s'", r.FormValue("asset_tag"), r.FormValue("tecnico"))

    // Validar campos obrigatórios
    if r.FormValue("asset_tag") == "" || r.FormValue("descricao_problema") == "" || r.FormValue("tecnico") == "" {
        log.Printf("❌ Campos obrigatórios faltando: asset_tag=%s, descricao_problema=%s, tecnico=%s",
            r.FormValue("asset_tag"), r.FormValue("descricao_problema"), r.FormValue("tecnico"))
        
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest )
        json.NewEncoder(w).Encode(map[string]string{"success": "false", "message": "Campos obrigatórios: Asset Tag, Descrição do Problema e Técnico."})
        return
    }

    // Converter custo estimado com tratamento de erro
    custoEstimado := 0.0
    if custoStr := r.FormValue("custo_estimado"); custoStr != "" {
        if custo, err := strconv.ParseFloat(custoStr, 64); err == nil {
            custoEstimado = custo
        }
    }

    // Criar estrutura da ficha com valores padrão
    ficha := models.FichaSuporte{
        AssetID:              parseInt(r.FormValue("asset_id")),
        AssetTag:             r.FormValue("asset_tag"),
        PatrimonioPrefeitura: r.FormValue("patrimonio_prefeitura"),
        NomeEquipamento:      r.FormValue("nome_equipamento"),
        Modelo:               r.FormValue("modelo"),
        NumeroSerie:          r.FormValue("numero_serie"),
        Localizacao:          r.FormValue("localizacao"),
        Usuario:              r.FormValue("usuario"),
        Departamento:         r.FormValue("departamento"),
        Tecnico:              r.FormValue("tecnico"),
        TipoAtendimento:      r.FormValue("tipo_atendimento"),
        Prioridade:           r.FormValue("prioridade"),
        Status:               r.FormValue("status"), // Usando o status do formulário
        DescricaoProblema:    r.FormValue("descricao_problema"),
        Sintomas:             r.FormValue("sintomas"),
        AcoesRealizadas:      r.FormValue("acoes_realizadas"),
        SolucaoImplementada:  r.FormValue("solucao_implementada"),
        PecasUtilizadas:      r.FormValue("pecas_utilizadas"),
        TempoServico:         r.FormValue("tempo_servico"),
        Observacoes:          r.FormValue("observacoes"),
        DataAbertura:         time.Now(),
        CustoEstimado: custoEstimado,
    }

    log.Printf("💾 SALVAR-FICHA: Tentando salvar ficha para asset: %s", ficha.AssetTag)

    // Salvar no banco
    id, err := database.SalvarFicha(ficha)
    if err != nil {
        log.Printf("❌ ERRO ao salvar ficha no banco: %v", err)
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError )
        json.NewEncoder(w).Encode(map[string]string{"success": "false", "message": "Erro interno ao salvar no banco de dados."})
        return
    }

    log.Printf("✅ Ficha salva com sucesso ID: %d", id)

    // Retornar sucesso
    response := map[string]interface{}{
        "success": true,
        "id":      id,
        "message": "Ficha salva com sucesso!",
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}


// HistoricoFichasHandler mostra o histórico de fichas
func HistoricoFichasHandler(w http.ResponseWriter, r *http.Request) {
    fichas, err := database.BuscarHistorico(100)
    if err != nil {
        http.Error(w, "Erro ao buscar histórico: "+err.Error(), http.StatusInternalServerError)
        return
    }

    tmpl, err := template.ParseFiles("templates/historico.html")
    if err != nil {
        http.Error(w, "Erro ao carregar template", http.StatusInternalServerError)
        return
    }

    tmpl.Execute(w, fichas)
}

// BuscarFichaHandler busca uma ficha específica por ID
func BuscarFichaHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Query().Get("id")
    if idStr == "" {
        http.Error(w, "ID não especificado", http.StatusBadRequest)
        return
    }

    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "ID inválido", http.StatusBadRequest)
        return
    }

    ficha, err := database.BuscarFichaPorID(id)
    if err != nil {
        http.Error(w, "Ficha não encontrada", http.StatusNotFound)
        return
    }

    // Retornar como JSON
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(ficha)
}

// Função auxiliar para converter string para int
func parseInt(s string) int {
    if s == "" {
        return 0
    }
    i, err := strconv.Atoi(s)
    if err != nil {
        return 0
    }
    return i
}

// handlers/ficha_handler.go - Atualize a função GerarPDFFichaHandler
func GerarPDFFichaHandler(w http.ResponseWriter, r *http.Request) {
    log.Printf("📄 GERAR-PDF-FICHA: Iniciando")
    
    idStr := r.URL.Query().Get("id")
    if idStr == "" {
        http.Error(w, "ID não especificado", http.StatusBadRequest)
        return
    }

    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "ID inválido", http.StatusBadRequest)
        return
    }

    log.Printf("📄 GERAR-PDF-FICHA: Buscando ficha ID: %d", id)

    // Buscar ficha do banco
    ficha, err := database.BuscarFichaPorID(id)
    if err != nil {
        log.Printf("❌ GERAR-PDF-FICHA: Ficha não encontrada: %v", err)
        http.Error(w, "Ficha não encontrada", http.StatusNotFound)
        return
    }

    log.Printf("✅ GERAR-PDF-FICHA: Ficha encontrada: %s", ficha.AssetTag)

    // Gerar PDF usando o serviço
    err = services.GeneratePDFFicha(w, ficha)
    if err != nil {
        log.Printf("❌ GERAR-PDF-FICHA: Erro ao gerar PDF: %v", err)
        http.Error(w, "Erro ao gerar PDF: "+err.Error(), http.StatusInternalServerError)
        return
    }

    log.Printf("✅ GERAR-PDF-FICHA: PDF gerado com sucesso para ficha ID: %d", id)
}