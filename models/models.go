package models

import (
    "database/sql"
    "time"
)

// FichaData representa os dados do equipamento vindo do Snipe-IT
type FichaData struct {
    ID              int    `json:"id"`
    Name            string `json:"name"`
    AssetTag        string `json:"asset_tag"`
    Serial          string `json:"serial"`
    Model           string `json:"model"`
    ModelNumber     string `json:"model_number"`
    Category        string `json:"category"`
    Manufacturer    string `json:"manufacturer"`
    Supplier        string `json:"supplier"`
    Status          string `json:"status"`
    StatusType      string `json:"status_type"`
    StatusMeta      string `json:"status_meta"`
    Company         string `json:"company"`
    Location        string `json:"location"`
    RTDLocation     string `json:"rtd_location"`
    AssignedTo      string `json:"assigned_to"`
    AssignedUser    string `json:"assigned_user"`
    AssignedEmail   string `json:"assigned_email"`
    EmployeeNumber  string `json:"employee_number"`
    JobTitle        string `json:"job_title"`
    CreatedAt       string `json:"created_at"`
    UpdatedAt       string `json:"updated_at"`
    PurchaseDate    string `json:"purchase_date"`
    WarrantyExpires string `json:"warranty_expires"`
    LastCheckout    string `json:"last_checkout"`
    NextAuditDate   string `json:"next_audit_date"`
    PurchaseCost    string `json:"purchase_cost"`
    BookValue       string `json:"book_value"`
    OrderNumber     string `json:"order_number"`
    CheckinCounter  int    `json:"checkin_counter"`
    CheckoutCounter int    `json:"checkout_counter"`
    RequestsCounter int    `json:"requests_counter"`
    WarrantyMonths  int    `json:"warranty_months"`
    Notes           string `json:"notes"`

    // Campos Personalizados
    MAC                    string `json:"mac"`
    Marca                  string `json:"marca"`
    LocalizacaoFisica      string `json:"localizacao_fisica"`
    PatrimonioPrefeitura   string `json:"patrimonio_prefeitura"`
    NumeroDeSerie          string `json:"numero_de_serie"`
    Processador            string `json:"processador"`
    RAM                    string `json:"ram"`
    Armazenamento          string `json:"armazenamento"`
    SistemaOperacional     string `json:"sistema_operacional"`
    PlacaDeVideo           string `json:"placa_de_video"`
    Portas                 string `json:"portas"`
    FonteDeAlimentacao     string `json:"fonte_de_alimentacao"`
    ModeloDoToner          string `json:"modelo_do_toner"`
    ProcessoAdministrativo string `json:"processo_administrativo"`

    // ADICIONE ESTES CAMPOS QUE ESTÃO FALTANDO:
    Department string `json:"department"` // ← ADICIONE ESTE CAMPO

    EntryDate string `json:"entry_date"`
}

// FichaSuporte representa uma ficha de atendimento completa
type FichaSuporte struct {
    ID                    int       `json:"id"`
    AssetID               int       `json:"asset_id"`
    AssetTag              string    `json:"asset_tag"`
    PatrimonioPrefeitura  string    `json:"patrimonio_prefeitura"`
    
    // Dados do Equipamento (do Snipe-IT)
    NomeEquipamento       string    `json:"nome_equipamento"`
    Modelo                string    `json:"modelo"`
    NumeroSerie           string    `json:"numero_serie"`
    Localizacao           string    `json:"localizacao"`
    Usuario               string    `json:"usuario"`
    Departamento          string    `json:"departamento"` // ← CORRIGI: estava "Departament"
    
    // Dados do Atendimento
    Tecnico               string    `json:"tecnico"`
    DataAbertura          time.Time `json:"data_abertura"`
    DataFechamento        sql.NullTime `json:"data_fechamento"`
    TipoAtendimento       string    `json:"tipo_atendimento"` // preventivo, corretivo, instalacao
    Prioridade            string    `json:"prioridade"` // baixa, media, alta, critica
    Status                string    `json:"status"` // aberto, em_andamento, resolvido, fechado
    
    // Descrição do Problema
    DescricaoProblema     string    `json:"descricao_problema"`
    Sintomas              string    `json:"sintomas"`
    CausaProvavel         string    `json:"causa_provavel"`
    
    // Ações Realizadas
    AcoesRealizadas       string    `json:"acoes_realizadas"`
    SolucaoImplementada   string    `json:"solucao_implementada"`
    TestesRealizados      string    `json:"testes_realizados"`
    
    // Materiais e Peças
    PecasUtilizadas       string    `json:"pecas_utilizadas"`
    MateriaisConsumidos   string    `json:"materiais_consumidos"`
    
    // Tempo e Custos
    TempoServico          string    `json:"tempo_servico"` // em horas
    CustoEstimado         float64   `json:"custo_estimado"`
    
    // Observações
    Observacoes           string    `json:"observacoes"`
    ProximosPassos        string    `json:"proximos_passos"`
    
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`
}

// HistoricoFicha para listagem
type HistoricoFicha struct {
    ID               int       `json:"id"`
    AssetTag         string    `json:"asset_tag"`
    Tecnico          string    `json:"tecnico"`
    DataAbertura     time.Time `json:"data_abertura"`
    TipoAtendimento  string    `json:"tipo_atendimento"`
    Prioridade       string    `json:"prioridade"`
    Status           string    `json:"status"`
    DescricaoProblema string   `json:"descricao_problema"`
}

// TemplateData para o formulário
type TemplateData struct {
    Equipamento FichaData
    Tecnicos    []string
}