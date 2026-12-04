package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/sirupsen/logrus"
)

var token string

func Init() {
	var err error
	token, err = LoginAlertManager()
	if err != nil {
		return
	}
}

func CreateAlertManagerTenant(clusterId string) (*models.TenantResponse, error) {
	alertReq := models.HttpRequest{
		Method:       "POST",
		Endpoint:     fmt.Sprintf("/tenants/%s", clusterId),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return CreateAlertManagerTenant(clusterId)
		}
		return nil, err
	}
	resp := models.TenantResponse{}
	if data, ok := alertResp["data"]; ok {
		dataBytes, _ := json.Marshal(data)
		err := json.Unmarshal(dataBytes, &resp)
		if err != nil {
			return nil, err
		}
	}
	return &resp, nil
}

func GetAlertManagerTenantDetail(clusterId string) (*models.TenantResponse, error) {
	alertReq := models.HttpRequest{
		Method:       "GET",
		Endpoint:     fmt.Sprintf("/tenants/%s", clusterId),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return GetAlertManagerTenantDetail(clusterId)
		}
		return nil, err
	}
	resp := models.TenantResponse{}
	if data, ok := alertResp["data"]; ok {
		dataBytes, _ := json.Marshal(data)
		err := json.Unmarshal(dataBytes, &resp)
		if err != nil {
			return nil, err
		}
	}
	return &resp, nil
}

func AlertTemplateList(clusterId, namespace string) (*[]models.TemplateListResp, error) {
	alertReq := models.HttpRequest{
		Method:       "GET",
		Endpoint:     fmt.Sprintf("/templates/%s/%s", clusterId, namespace),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return AlertTemplateList(clusterId, namespace)
		}
		return nil, err
	}
	resp := []models.TemplateListResp{}
	if data, ok := alertResp["data"]; ok {
		dataBytes, _ := json.Marshal(data)
		err := json.Unmarshal(dataBytes, &resp)
		if err != nil {
			return nil, err
		}
	}
	return &resp, nil
}

func AlertTemplateRulesDetail(clusterId, namespace, template string) (*models.TemplateDetailResp, error) {
	alertReq := models.HttpRequest{
		Method:       "GET",
		Endpoint:     fmt.Sprintf("/templates/%s/%s/%s", clusterId, namespace, template),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return AlertTemplateRulesDetail(clusterId, namespace, template)
		}
		return nil, err
	}
	resp := &models.TemplateDetailResp{}
	if data, ok := alertResp["data"]; ok {
		dataBytes, _ := json.Marshal(data)
		err := json.Unmarshal(dataBytes, &resp)
		if err != nil {
			return nil, err
		}
	}
	return resp, nil
}

func InstallRules(clusterId, namespace, template string, annotations map[string]string) error {
	ruleBody := &models.TemplateRequest{
		TemplateName: template,
		Annotations:  annotations,
	}
	tempBytes, _ := json.Marshal(ruleBody)
	alertReq := models.HttpRequest{
		Method:       "POST",
		Endpoint:     fmt.Sprintf("/templates/%s/%s", clusterId, namespace),
		Body:         bytes.NewReader(tempBytes),
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	_, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return fmt.Errorf("alert manager login failed")
			}
			return InstallRules(clusterId, namespace, template, annotations)
		}
		return err
	}
	return nil
}

func UninstallTemplate(clusterId, namespace, template string) error {
	alertReq := models.HttpRequest{
		Method:       "DELETE",
		Endpoint:     fmt.Sprintf("/templates/%s/%s/%s", clusterId, namespace, template),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	_, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return fmt.Errorf("alert manager login failed")
			}
			return UninstallTemplate(clusterId, namespace, template)
		}
		return err
	}
	return nil
}

func UpdateRule(clusterId, namespace, template string, ruleReq *models.RuleRequest) error {
	tempBytes, _ := json.Marshal(ruleReq)
	alertReq := models.HttpRequest{
		Method:       "PUT",
		Endpoint:     fmt.Sprintf("/templates/%s/%s/%s", clusterId, namespace, template),
		Body:         bytes.NewReader(tempBytes),
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	_, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return fmt.Errorf("alert manager login failed")
			}
			return UpdateRule(clusterId, namespace, template, ruleReq)
		}
		return err
	}
	return nil
}

func AlertList(clusterId, namespace string) (*models.Alert, error) {
	alertReq := models.HttpRequest{
		Method:       "GET",
		Endpoint:     fmt.Sprintf("/alerts/%s/%s", clusterId, namespace),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return AlertList(clusterId, namespace)
		}
		return nil, err
	}
	resp := models.Alert{}
	if data, ok := alertResp["data"]; ok {
		dataBytes, _ := json.Marshal(data)
		err := json.Unmarshal(dataBytes, &resp)
		if err != nil {
			return nil, err
		}
	}
	return &resp, nil
}

func CreateAlert(clusterId, namespace string, req *models.Alert) error {
	reqBytes, _ := json.Marshal(req)
	alertReq := models.HttpRequest{
		Method:       "POST",
		Endpoint:     fmt.Sprintf("/alerts/%s/%s", clusterId, namespace),
		Body:         bytes.NewReader(reqBytes),
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	_, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return fmt.Errorf("alert manager login failed")
			}
			return CreateAlert(clusterId, namespace, req)
		}
		return err
	}
	return nil
}

func DeleteAlert(clusterId, namespace string) error {
	alertReq := models.HttpRequest{
		Method:       "DELETE",
		Endpoint:     fmt.Sprintf("/alerts/%s/%s", clusterId, namespace),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	_, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return fmt.Errorf("alert manager login failed")
			}
			return DeleteAlert(clusterId, namespace)
		}
		return err
	}
	return nil
}

func RulesDashboard(clusterId, namespace, stateType string) (*models.RulesDashboard, error) {
	alertReq := models.HttpRequest{
		Method:       "GET",
		Endpoint:     fmt.Sprintf("/status/%s/%s?state_type=%s", clusterId, namespace, stateType),
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return RulesDashboard(clusterId, namespace, stateType)
		}
		return nil, err
	}
	resp := models.RulesDashboard{}
	if data, ok := alertResp["data"]; ok {
		dataBytes, _ := json.Marshal(data)
		err := json.Unmarshal(dataBytes, &resp)
		if err != nil {
			return nil, err
		}
	}
	return &resp, nil
}

func GetAlertHistory(clusterId, namespace string, alertParams models.AlertListRequest) (*models.AlertHistoryListResponse, error) {
	endpoint := fmt.Sprintf("/alert-history/%s/%s", clusterId, namespace)
	queryParams := constructQueryParams(alertParams)
	if queryParams != "" {
		endpoint += "?" + queryParams
	}
	alertReq := models.HttpRequest{
		Method:       "GET",
		Endpoint:     endpoint,
		Body:         nil,
		Token:        token,
		ResponseCode: http.StatusOK,
	}
	alertResp, status, err := AlertManagerRequest(&alertReq)
	if err != nil {
		if status == http.StatusUnauthorized {
			token, err = LoginAlertManager()
			if err != nil {
				return nil, err
			}
			time.Sleep(2 * time.Second)
			if token == "" {
				return nil, fmt.Errorf("alert manager login failed")
			}
			return GetAlertHistory(clusterId, namespace, alertParams)
		}
		return nil, err
	}
	resp := models.AlertHistoryListResponse{}
	dataBytes, _ := json.Marshal(alertResp)
	err = json.Unmarshal(dataBytes, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func LoginAlertManager() (string, error) {
	req := models.AlertManagerLoginRequest{
		Email:    os.Getenv("ALERT_MANAGER_USER"),
		Password: os.Getenv("ALERT_MANAGER_PASSWORD"),
	}
	reqBytes, _ := json.Marshal(req)
	loginReq := &models.HttpRequest{
		Method:       "POST",
		Endpoint:     "/users/login",
		Body:         bytes.NewReader(reqBytes),
		ResponseCode: http.StatusOK,
	}
	resp, _, err := AlertManagerRequest(loginReq)
	if err != nil {
		logrus.Error("error while logging :: ", err)
		return "", err
	}
	if d, ok := resp["data"].(string); ok {
		return d, nil
	}
	return "", err
}

func AlertManagerRequest(req *models.HttpRequest) (map[string]interface{}, int, error) {
	alertmanagerUrl := os.Getenv("ALERT_MANAGER_URL")
	requestURL := fmt.Sprintf("%s%s", alertmanagerUrl, req.Endpoint)
	request, err := http.NewRequest(req.Method, requestURL, req.Body)
	if err != nil {
		logrus.Error("Error creating request:", err)
		return nil, http.StatusBadRequest, err
	}
	if req.Token != "" {
		request.Header.Add("authorization", "bearer "+req.Token)
	}
	client := &http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		logrus.Error("Error sending request ::", err)
		return nil, http.StatusBadRequest, err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.Error("Error reading response body:", err)
		return nil, http.StatusBadRequest, err
	}
	if resp.StatusCode != req.ResponseCode {
		logrus.Errorf("Response failed with status code: %d and err :: %v\n", resp.StatusCode, string(respBody))
		return nil, resp.StatusCode, fmt.Errorf("response failed with err :: %v", resp.Status)
	}
	responseMap := map[string]interface{}{}
	err = json.Unmarshal(respBody, &responseMap)
	if err != nil {
		logrus.Error("error unmarshalling json respnose:", err)
		return nil, http.StatusInternalServerError, err
	}
	return responseMap, http.StatusOK, nil
}

func constructQueryParams(alertParams models.AlertListRequest) string {
	queryParams := url.Values{}

	if alertParams.Page != 0 {
		queryParams.Set("page", strconv.Itoa(alertParams.Page))
	}
	if alertParams.Size != 0 {
		queryParams.Set("size", strconv.Itoa(alertParams.Size))
	}
	if alertParams.SortColumn != "" {
		queryParams.Set("sort_column", alertParams.SortColumn)
	}
	if alertParams.SortDirection != "" {
		queryParams.Set("sort_direction", alertParams.SortDirection)
	}
	if alertParams.StartDate != "" {
		queryParams.Set("start_date", alertParams.StartDate)
	}
	if alertParams.EndDate != "" {
		queryParams.Set("end_date", alertParams.EndDate)
	}

	return queryParams.Encode()
}
