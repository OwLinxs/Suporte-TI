package services

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
    "suporte-ti/models"
)

const (
    snipeitURL = "http://192.168.1.124/api/v1"
    apiKey     = "eyJ0eXAiOiJKV1QiLCJhbGciOiJSUzI1NiJ9.eyJhdWQiOiIxIiwianRpIjoiY2FmY2U1ODM3NTc2OWMzOWNlMmQyMTA4ZDIyOTc4ZWQ4NmIxZDQ0MjZhYmYzZWU3MzIwY2E5YTliN2Q2MTlmOTQwODNmNWY1YzI1OTExM2IiLCJpYXQiOjE3NTg3MTMwNzAuMzU2NDk3LCJuYmYiOjE3NTg3MTMwNzAuMzU2NTAyLCJleHAiOjIyMzIwOTg2NzAuMDc5MDQ0LCJzdWIiOiIxIiwic2NvcGVzIjpbXX0.vujP-MNNr5XzN3wWA0Lfbo8fU7HE-duEGS45ExEaCl4Xz7JiwWca8tPNm8RBctosSibXjj23iNgAoFvI_xZITDY6mLnCfhs4ZLqf7-8dtR0Ad0RmstPG_Lf43vsvWqU5cQxj4qYC65h7sQ3_3GXGZjFoIP5HSfV6JPxrX_x7qtiZJxAok4Ht750XkHvip6mnAbyp4i46mLm0YAm0YWFbJn3w811feVeKNrDO_PlLNaqu6_sSY90i01xqkwbUQuFhOXim9tt9n2LLctNB9lXwN-BGX8Ttp9nuCOTEksPGuIFzzWSAFKotcZ-Ly-KyvfP1fCBY1Ug5nov1R9NTkoR-M2Ng4Y9QmqwNPUWFTCpJPdrYTdZhtcQ8EWGlHERe0F95-RGAgtjPxuCsQZAvfphIu1YUfE-c0nLzutb7vszUAWud9rZRqnIXMXywx-AmjldFoKfaugtqMg4YsrU_GV_PCCN3_437GUsij98KXKoeJmtNowJwTwjwp_iu6IY9z2i4I78JKXd65uYoJfjf11nmULNGYL4GXpBU2SoGEp3AJKtv29zNZ0I34acPX-b5NYE0DJxWUizifOe_OI5spqNAk-sDESojhRNq2OjFaC1tVkiFjbuPTSGdW6Th-Q8qTq2yKE2xWVhPAUpAeuNnCFM9smfxf6fbXXO9CbOKBMkASyo"
)

// --- ESTRUTURAS PARA A API DO SNIPE-IT ---
type ApiResponse struct {
    Status   string       `json:"status"`
    Messages interface{}  `json:"messages"`
    Payload  AssetPayload `json:"payload"`
}

type AssetPayload struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    AssetTag string `json:"asset_tag"`
    Serial   string `json:"serial"`
    Model    struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"model"`
    ModelNumber string `json:"model_number"`
    StatusLabel struct {
        ID         int    `json:"id"`
        Name       string `json:"name"`
        StatusType string `json:"status_type"`
        StatusMeta string `json:"status_meta"`
    } `json:"status_label"`
    Category struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"category"`
    Manufacturer struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"manufacturer"`
    Supplier struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"supplier"`
    Notes       string `json:"notes"`
    OrderNumber string `json:"order_number"`
    Company     struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"company"`
    Location struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"location"`
    RTDLocation struct {
        ID   int    `json:"id"`
        Name string `json:"name"`
    } `json:"rtd_location"`
    AssignedTo struct {
        ID             int    `json:"id"`
        Username       string `json:"username"`
        Name           string `json:"name"`
        FirstName      string `json:"first_name"`
        LastName       string `json:"last_name"`
        Email          string `json:"email"`
        EmployeeNumber string `json:"employee_number"`
        Type           string `json:"type"`
    } `json:"assigned_to"`
    JobTitle        string `json:"jobtitle"`
    WarrantyMonths  int    `json:"warranty_months"`
    WarrantyExpires string `json:"warranty_expires"`
    CreatedAt       struct {
        Datetime  string `json:"datetime"`
        Formatted string `json:"formatted"`
    } `json:"created_at"`
    UpdatedAt struct {
        Datetime  string `json:"datetime"`
        Formatted string `json:"formatted"`
    } `json:"updated_at"`
    LastAuditDate string `json:"last_audit_date"`
    NextAuditDate string `json:"next_audit_date"`
    PurchaseDate  string `json:"purchase_date"`
    PurchaseCost  string `json:"purchase_cost"`
    LastCheckout  struct {
        Datetime  string `json:"datetime"`
        Formatted string `json:"formatted"`
    } `json:"last_checkout"`
    CheckinCounter  int    `json:"checkin_counter"`
    CheckoutCounter int    `json:"checkout_counter"`
    RequestsCounter int    `json:"requests_counter"`
    BookValue       string `json:"book_value"`
    CustomFields    map[string]struct {
        Field       string `json:"field"`
        Value       string `json:"value"`
        FieldFormat string `json:"field_format"`
        Element     string `json:"element"`
    } `json:"custom_fields"`
}

// --- FUNÇÕES DO SERVIÇO SNIPE-IT ---

func GetAsset(identificador string) (models.FichaData, error) {
    var ficha models.FichaData
    var err error

    identificador = strings.TrimSpace(identificador)
    if identificador == "" {
        return ficha, fmt.Errorf("identificador não pode estar vazio")
    }

    fmt.Printf("DEBUG: Iniciando busca por: '%s'\n", identificador)

    // Identifica o tipo do identificador para buscar na ordem correta
    tipo := identificarTipo(identificador)
    fmt.Printf("DEBUG: Identificador classificado como: %s\n", tipo)

    // Busca baseada no tipo identificado
    switch tipo {
    case "mac":
        ficha, err = getAssetByMAC(identificador)
        if err == nil {
            return ficha, nil
        }
        ficha, err = getAssetByTag(identificador)

    case "patrimonio":
        ficha, err = getAssetByPatrimonioPrefeitura(identificador)
        if err == nil {
            return ficha, nil
        }
        ficha, err = getAssetByTag(identificador)

    default:
        ficha, err = getAssetByTag(identificador)
        if err == nil {
            return ficha, nil
        }
        ficha, err = getAssetByPatrimonioPrefeitura(identificador)
    }

    if err != nil {
        return models.FichaData{}, fmt.Errorf("ativo não encontrado: %s", identificador)
    }

    return ficha, nil
}

func getAssetByTag(assetTag string) (models.FichaData, error) {
    var ficha models.FichaData
    client := &http.Client{Timeout: 30 * time.Second}

    url := fmt.Sprintf("%s/hardware/%s", snipeitURL, assetTag)
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return ficha, err
    }
    req.Header.Add("Authorization", "Bearer "+apiKey)
    req.Header.Add("Accept", "application/json")

    resp, err := client.Do(req)
    if err != nil {
        return ficha, err
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    if resp.StatusCode != http.StatusOK {
        return ficha, fmt.Errorf("erro: status %d - %s", resp.StatusCode, string(body))
    }

    var apiResp ApiResponse
    if err := json.Unmarshal(body, &apiResp); err != nil {
        return ficha, fmt.Errorf("falha no parse JSON: %v", err)
    }

    if apiResp.Payload.ID == 0 {
        var fallback AssetPayload
        if err := json.Unmarshal(body, &fallback); err == nil && fallback.ID != 0 {
            return convertToFichaData(fallback), nil
        }
        return ficha, fmt.Errorf("ativo não encontrado ou resposta inválida")
    }

    return convertToFichaData(apiResp.Payload), nil
}

func getAssetByPatrimonioPrefeitura(patrimonio string) (models.FichaData, error) {
    var ficha models.FichaData
    client := &http.Client{Timeout: 30 * time.Second}

    url := fmt.Sprintf("%s/hardware?search=%s", snipeitURL, patrimonio)
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return ficha, err
    }
    req.Header.Add("Authorization", "Bearer "+apiKey)
    req.Header.Add("Accept", "application/json")

    resp, err := client.Do(req)
    if err != nil {
        return ficha, err
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    if resp.StatusCode != http.StatusOK {
        return ficha, fmt.Errorf("erro na busca: status %d", resp.StatusCode)
    }

    type SearchResponse struct {
        Total int            `json:"total"`
        Rows  []AssetPayload `json:"rows"`
    }

    var searchResp SearchResponse
    if err := json.Unmarshal(body, &searchResp); err != nil {
        return ficha, fmt.Errorf("falha no parse da busca: %v", err)
    }

    for _, asset := range searchResp.Rows {
        campos := mapearCamposPersonalizados(asset.CustomFields)
        patrimonioEncontrado := campos["Patrimonio Prefeitura"]

        if patrimonioEncontrado == patrimonio {
            return convertToFichaData(asset), nil
        }
    }

    return ficha, fmt.Errorf("patrimônio da prefeitura não encontrado: %s", patrimonio)
}

func getAssetByMAC(macAddress string) (models.FichaData, error) {
    var ficha models.FichaData
    client := &http.Client{Timeout: 30 * time.Second}

    url := fmt.Sprintf("%s/hardware?search=%s", snipeitURL, macAddress)
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return ficha, err
    }
    req.Header.Add("Authorization", "Bearer "+apiKey)
    req.Header.Add("Accept", "application/json")

    resp, err := client.Do(req)
    if err != nil {
        return ficha, err
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    if resp.StatusCode != http.StatusOK {
        return ficha, fmt.Errorf("erro na busca MAC: status %d", resp.StatusCode)
    }

    type SearchResponse struct {
        Total int            `json:"total"`
        Rows  []AssetPayload `json:"rows"`
    }

    var searchResp SearchResponse
    if err := json.Unmarshal(body, &searchResp); err != nil {
        return ficha, fmt.Errorf("falha no parse da busca MAC: %v", err)
    }

    macNormalized := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(macAddress, ":", ""), "-", ""), ".", ""))

    for _, asset := range searchResp.Rows {
        campos := mapearCamposPersonalizados(asset.CustomFields)
        macEncontrado := campos["MAC"]
        macEncontradoNormalized := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(macEncontrado, ":", ""), "-", ""), ".", ""))

        if macEncontradoNormalized == macNormalized && macEncontradoNormalized != "" {
            return convertToFichaData(asset), nil
        }
    }

    return ficha, fmt.Errorf("MAC address não encontrado: %s", macAddress)
}

func identificarTipo(identificador string) string {
    cleanID := strings.ToUpper(strings.TrimSpace(identificador))

    if strings.Contains(cleanID, ":") || strings.Contains(cleanID, "-") {
        return "mac"
    }

    if _, err := fmt.Sscanf(cleanID, "%d", new(int)); err == nil {
        return "patrimonio"
    }

    return "asset_tag"
}

func mapearCamposPersonalizados(customFields map[string]struct {
    Field       string `json:"field"`
    Value       string `json:"value"`
    FieldFormat string `json:"field_format"`
    Element     string `json:"element"`
}) map[string]string {

    campos := make(map[string]string)

    nomesCampos := []string{
        "MAC", "Marca", "Localizacao Fisica", "Patrimonio Prefeitura",
        "Numero de Serie", "Processador", "RAM (GB)", "Armazenamento",
        "Sistema Operacional", "Placa de Video", "Portas",
        "Fonte de Alimentacao", "Modelo do Toner", "Processo Administrativo",
    }

    for nomeCampo, field := range customFields {
        for _, esperado := range nomesCampos {
            if strings.EqualFold(nomeCampo, esperado) {
                campos[esperado] = field.Value
                break
            }
        }
    }

    return campos
}

// No services/snipeit_service.go, na função convertToFichaData:
func convertToFichaData(p AssetPayload) models.FichaData {
    ficha := models.FichaData{
        ID:              p.ID,
        Name:            p.Name,
        AssetTag:        p.AssetTag,
        Serial:          p.Serial,
        Model:           p.Model.Name,
        ModelNumber:     p.ModelNumber,
        Category:        p.Category.Name,
        Manufacturer:    p.Manufacturer.Name,
        Supplier:        p.Supplier.Name,
        Status:          p.StatusLabel.Name,
        StatusType:      p.StatusLabel.StatusType,
        StatusMeta:      p.StatusLabel.StatusMeta,
        Company:         p.Company.Name,
        Location:        p.Location.Name,
        RTDLocation:     p.RTDLocation.Name,
        AssignedTo:      p.AssignedTo.Name,
        AssignedUser:    p.AssignedTo.Username,
        AssignedEmail:   p.AssignedTo.Email,
        EmployeeNumber:  p.AssignedTo.EmployeeNumber,
        JobTitle:        p.JobTitle,
        CreatedAt:       p.CreatedAt.Formatted,
        UpdatedAt:       p.UpdatedAt.Formatted,
        PurchaseDate:    p.PurchaseDate,
        WarrantyExpires: p.WarrantyExpires,
        LastCheckout:    p.LastCheckout.Formatted,
        NextAuditDate:   p.NextAuditDate,
        PurchaseCost:    p.PurchaseCost,
        BookValue:       p.BookValue,
        OrderNumber:     p.OrderNumber,
        CheckinCounter:  p.CheckinCounter,
        CheckoutCounter: p.CheckoutCounter,
        RequestsCounter: p.RequestsCounter,
        WarrantyMonths:  p.WarrantyMonths,
        Notes:           p.Notes,
        EntryDate:       time.Now().Format("02/01/2006 15:04:05"),
        
        // ADICIONE ESTE CAMPO:
        Department:      "", // Inicialmente vazio, vamos mapear dos custom fields
    }

    camposMapeados := mapearCamposPersonalizados(p.CustomFields)

    ficha.MAC = camposMapeados["MAC"]
    ficha.Marca = camposMapeados["Marca"]
    ficha.LocalizacaoFisica = camposMapeados["Localizacao Fisica"]
    ficha.PatrimonioPrefeitura = camposMapeados["Patrimonio Prefeitura"]
    ficha.NumeroDeSerie = camposMapeados["Numero de Serie"]
    ficha.Processador = camposMapeados["Processador"]
    ficha.RAM = camposMapeados["RAM (GB)"]
    ficha.Armazenamento = camposMapeados["Armazenamento"]
    ficha.SistemaOperacional = camposMapeados["Sistema Operacional"]
    ficha.PlacaDeVideo = camposMapeados["Placa de Video"]
    ficha.Portas = camposMapeados["Portas"]
    ficha.FonteDeAlimentacao = camposMapeados["Fonte de Alimentacao"]
    ficha.ModeloDoToner = camposMapeados["Modelo do Toner"]
    ficha.ProcessoAdministrativo = camposMapeados["Processo Administrativo"]
    
    // ADICIONE MAIS CAMPOS QUE POSSUAM DEPARTAMENTO:
    ficha.Department = camposMapeados["Departamento"] // ou o nome do campo no Snipe-IT

    return ficha
}