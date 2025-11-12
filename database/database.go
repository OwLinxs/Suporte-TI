package database

import (
    "database/sql"
    "fmt"
    //"log"
    "suporte-ti/models"

    _ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() error {
    var err error
    // Altere para suas credenciais
    dsn := "root:#Fragata014032@tcp(localhost:3306)/suporte_ti?parseTime=true"
    DB, err = sql.Open("mysql", dsn)
    if err != nil {
        return err
    }

    err = DB.Ping()
    if err != nil {
        return err
    }

    fmt.Println("Conectado ao banco de dados!")
    return createTables()
}

func createTables() error {
    createTableSQL := `
    CREATE TABLE IF NOT EXISTS fichas_suporte (
        id INT AUTO_INCREMENT PRIMARY KEY,
        asset_id INT NOT NULL,
        asset_tag VARCHAR(50) NOT NULL,
        patrimonio_prefeitura VARCHAR(100),
        
        -- Dados do Equipamento
        nome_equipamento VARCHAR(255),
        modelo VARCHAR(255),
        numero_serie VARCHAR(100),
        localizacao VARCHAR(255),
        usuario VARCHAR(255),
        departamento VARCHAR(255),
        
        -- Dados do Atendimento
        tecnico VARCHAR(255) NOT NULL,
        data_abertura DATETIME DEFAULT CURRENT_TIMESTAMP,
        data_fechamento DATETIME NULL,
        tipo_atendimento ENUM('preventivo', 'corretivo', 'instalacao', 'outro') NOT NULL,
        prioridade ENUM('baixa', 'media', 'alta', 'critica') NOT NULL,
        status ENUM('aberto', 'em_andamento', 'aguardando_pecas', 'resolvido', 'fechado') NOT NULL,
        
        -- Descrição do Problema
        descricao_problema TEXT,
        sintomas TEXT,
        causa_provavel TEXT,
        
        -- Ações Realizadas
        acoes_realizadas TEXT,
        solucao_implementada TEXT,
        testes_realizados TEXT,
        
        -- Materiais e Peças
        pecas_utilizadas TEXT,
        materiais_consumidos TEXT,
        
        -- Tempo e Custos
        tempo_servico VARCHAR(50),
        custo_estimado DECIMAL(10,2) DEFAULT 0.00,
        
        -- Observações
        observacoes TEXT,
        proximos_passos TEXT,
        
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
        
        INDEX idx_asset_tag (asset_tag),
        INDEX idx_tecnico (tecnico),
        INDEX idx_data_abertura (data_abertura),
        INDEX idx_status (status)
    );`

    _, err := DB.Exec(createTableSQL)
    if err != nil {
        return fmt.Errorf("erro ao criar tabela: %v", err)
    }

    fmt.Println("Tabela 'fichas_suporte' criada/verificada com sucesso!")
    return nil
}

// SalvarFicha salva uma nova ficha no banco
func SalvarFicha(ficha models.FichaSuporte) (int64, error) {
    query := `
    INSERT INTO fichas_suporte (
        asset_id, asset_tag, patrimonio_prefeitura, nome_equipamento, modelo, 
        numero_serie, localizacao, usuario, departamento, tecnico, 
        tipo_atendimento, prioridade, status, descricao_problema, sintomas, 
        causa_provavel, acoes_realizadas, solucao_implementada, testes_realizados,
        pecas_utilizadas, materiais_consumidos, tempo_servico, custo_estimado,
        observacoes, proximos_passos
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

    result, err := DB.Exec(query,
        ficha.AssetID, ficha.AssetTag, ficha.PatrimonioPrefeitura, ficha.NomeEquipamento,
        ficha.Modelo, ficha.NumeroSerie, ficha.Localizacao, ficha.Usuario, ficha.Departamento,
        ficha.Tecnico, ficha.TipoAtendimento, ficha.Prioridade, ficha.Status,
        ficha.DescricaoProblema, ficha.Sintomas, ficha.CausaProvavel, ficha.AcoesRealizadas,
        ficha.SolucaoImplementada, ficha.TestesRealizados, ficha.PecasUtilizadas,
        ficha.MateriaisConsumidos, ficha.TempoServico, ficha.CustoEstimado,
        ficha.Observacoes, ficha.ProximosPassos)

    if err != nil {
        return 0, err
    }

    return result.LastInsertId()
}

// BuscarHistorico retorna o histórico de fichas
func BuscarHistorico(limit int) ([]models.HistoricoFicha, error) {
    query := `
    SELECT id, asset_tag, tecnico, data_abertura, tipo_atendimento, prioridade, status, descricao_problema
    FROM fichas_suporte 
    ORDER BY data_abertura DESC 
    LIMIT ?`

    rows, err := DB.Query(query, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var fichas []models.HistoricoFicha
    for rows.Next() {
        var ficha models.HistoricoFicha
        err := rows.Scan(
            &ficha.ID, &ficha.AssetTag, &ficha.Tecnico, &ficha.DataAbertura,
            &ficha.TipoAtendimento, &ficha.Prioridade, &ficha.Status, &ficha.DescricaoProblema)
        if err != nil {
            return nil, err
        }
        fichas = append(fichas, ficha)
    }

    return fichas, nil
}

// BuscarFichaPorID retorna uma ficha específica
func BuscarFichaPorID(id int) (models.FichaSuporte, error) {
    var ficha models.FichaSuporte
    
    query := `SELECT * FROM fichas_suporte WHERE id = ?`
    err := DB.QueryRow(query, id).Scan(
        &ficha.ID, &ficha.AssetID, &ficha.AssetTag, &ficha.PatrimonioPrefeitura,
        &ficha.NomeEquipamento, &ficha.Modelo, &ficha.NumeroSerie, &ficha.Localizacao,
        &ficha.Usuario, &ficha.Departamento, &ficha.Tecnico, &ficha.DataAbertura,
        &ficha.DataFechamento, &ficha.TipoAtendimento, &ficha.Prioridade, &ficha.Status,
        &ficha.DescricaoProblema, &ficha.Sintomas, &ficha.CausaProvavel, &ficha.AcoesRealizadas,
        &ficha.SolucaoImplementada, &ficha.TestesRealizados, &ficha.PecasUtilizadas,
        &ficha.MateriaisConsumidos, &ficha.TempoServico, &ficha.CustoEstimado,
        &ficha.Observacoes, &ficha.ProximosPassos, &ficha.CreatedAt, &ficha.UpdatedAt)
        
    return ficha, err
}