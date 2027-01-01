package aliyun

import (
	"ALLinSSL/backend/internal/access"
	"ALLinSSL/backend/public"
	"crypto/x509"
	"encoding/json"
	"fmt"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	esa "github.com/alibabacloud-go/esa-20240910/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// CreateEsaClient creates a new ESA client with the provided access key and secret.
func CreateEsaClient(accessKey, accessSecret string) (*esa.Client, error) {
	config := &openapi.Config{
		AccessKeyId:     tea.String(accessKey),
		AccessKeySecret: tea.String(accessSecret),
		Endpoint:        tea.String("esa.ap-southeast-1.aliyuncs.com"),
	}
	return esa.NewClient(config)
}

// UploadCertToESA 上传或更新 Alibaba Cloud ESA 的自定义证书。
func UploadCertToESA(client *esa.Client, siteID int64, certPEM, privkeyPEM string, existing *esa.ListCertificatesResponseBodyResult) error {
	req := &esa.SetCertificateRequest{
		SiteId:      tea.Int64(siteID),
		Type:        tea.String("upload"),
		Certificate: tea.String(certPEM),
		PrivateKey:  tea.String(privkeyPEM),
		Name:        tea.String(fmt.Sprintf("allinssl-%d", time.Now().UnixNano())),
	}
	if existing != nil {
		req.Id = tea.String(tea.StringValue(existing.Id))
		if name := tea.StringValue(existing.Name); name != "" {
			req.Name = tea.String(name)
		}
	}
	runtime := &util.RuntimeOptions{}

	_, err := client.SetCertificateWithOptions(req, runtime)
	if err != nil {
		return err
	}
	return nil
}

func DeployAliyunESA(cfg map[string]any) error {
	cert, ok := cfg["certificate"].(map[string]any)
	if !ok {
		return fmt.Errorf("证书不存在")
	}
	var providerID string
	switch v := cfg["provider_id"].(type) {
	case float64:
		providerID = strconv.Itoa(int(v))
	case string:
		providerID = v
	default:
		return fmt.Errorf("参数错误：provider_id")
	}
	//
	providerData, err := access.GetAccess(providerID)
	if err != nil {
		return err
	}
	providerConfigStr, ok := providerData["config"].(string)
	if !ok {
		return fmt.Errorf("api配置错误")
	}
	// 解析 JSON 配置
	var providerConfig map[string]string
	err = json.Unmarshal([]byte(providerConfigStr), &providerConfig)
	if err != nil {
		return err
	}

	switch cfg["site_id"].(type) {
	case float64:
		cfg["site_id"] = int64(cfg["site_id"].(float64))
	case string:
		siteID, err := strconv.ParseInt(cfg["site_id"].(string), 10, 64)
		if err != nil {
			return fmt.Errorf("site_id 格式错误: %w", err)
		}
		cfg["site_id"] = siteID
	case int:
		cfg["site_id"] = cfg["site_id"].(int64)
	default:
		return fmt.Errorf("site_id 格式错误")
	}

	client, err := CreateEsaClient(providerConfig["access_key_id"], providerConfig["access_key_secret"])
	if err != nil {
		return fmt.Errorf("创建 ESA 客户端失败: %w", err)
	}
	certPEM, ok := cert["cert"].(string)
	if !ok {
		return fmt.Errorf("证书内容不存在或格式错误")
	}
	privkeyPEM, ok := cert["key"].(string)
	if !ok {
		return fmt.Errorf("私钥内容不存在或格式错误")
	}
	parsedCert, err := public.ParseCertificate([]byte(certPEM))
	if err != nil {
		return fmt.Errorf("解析待部署证书失败: %w", err)
	}
	newDomains := certificateDomains(parsedCert)
	if len(newDomains) == 0 {
		return fmt.Errorf("待部署证书不包含可用域名")
	}
	siteID := cfg["site_id"].(int64)
	certificates, err := listSiteCertificates(client, siteID)
	if err != nil {
		return err
	}
	existing, err := selectUploadCertificate(certificates, newDomains)
	if err != nil {
		return err
	}
	err = UploadCertToESA(client, siteID, certPEM, privkeyPEM, existing)
	if err != nil {
		return fmt.Errorf("上传证书到 ESA 失败: %w", err)
	}
	return nil
}

func listSiteCertificates(client *esa.Client, siteID int64) ([]*esa.ListCertificatesResponseBodyResult, error) {
	const pageSize int64 = 50
	var all []*esa.ListCertificatesResponseBodyResult
	for page := int64(1); ; page++ {
		response, err := client.ListCertificates(&esa.ListCertificatesRequest{
			SiteId:     tea.Int64(siteID),
			PageNumber: tea.Int64(page),
			PageSize:   tea.Int64(pageSize),
			ValidOnly:  tea.Bool(false),
		})
		if err != nil {
			return nil, fmt.Errorf("查询 ESA 站点证书失败: %w", err)
		}
		if response == nil || response.Body == nil {
			return nil, fmt.Errorf("查询 ESA 站点证书失败：返回为空")
		}
		result := response.Body.Result
		if len(result) == 0 {
			break
		}
		all = append(all, result...)
		total := tea.Int64Value(response.Body.TotalCount)
		if total > 0 && int64(len(all)) >= total {
			break
		}
		if total <= 0 {
			actualPageSize := tea.Int64Value(response.Body.PageSize)
			if actualPageSize <= 0 {
				actualPageSize = pageSize
			}
			if int64(len(result)) < actualPageSize {
				break
			}
		}
	}
	return all, nil
}

func certificateDomains(cert *x509.Certificate) []string {
	names := append([]string{}, cert.DNSNames...)
	for _, ip := range cert.IPAddresses {
		names = append(names, ip.String())
	}
	names = append(names, cert.Subject.CommonName)
	return normalizeDomains(names)
}

func esaCertificateDomains(cert *esa.ListCertificatesResponseBodyResult) []string {
	names := []string{tea.StringValue(cert.CommonName)}
	names = append(names, strings.FieldsFunc(tea.StringValue(cert.SAN), func(r rune) bool {
		return r == ',' || r == ';' || unicode.IsSpace(r)
	})...)
	return normalizeDomains(names)
}

func normalizeDomains(domains []string) []string {
	seen := make(map[string]struct{}, len(domains))
	result := make([]string, 0, len(domains))
	for _, domain := range domains {
		domain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
		if domain == "" {
			continue
		}
		if _, ok := seen[domain]; ok {
			continue
		}
		seen[domain] = struct{}{}
		result = append(result, domain)
	}
	return result
}

func domainPatternCovers(pattern, domain string) bool {
	if pattern == domain {
		return true
	}
	if !strings.HasPrefix(pattern, "*.") || strings.HasPrefix(domain, "*.") {
		return false
	}
	suffix := pattern[1:]
	if !strings.HasSuffix(domain, suffix) {
		return false
	}
	label := strings.TrimSuffix(domain, suffix)
	return label != "" && !strings.Contains(label, ".")
}

func domainsOverlap(a, b []string) bool {
	for _, left := range a {
		for _, right := range b {
			if domainPatternCovers(left, right) || domainPatternCovers(right, left) {
				return true
			}
		}
	}
	return false
}

func missingDomains(newDomains, oldDomains []string) []string {
	var missing []string
	for _, oldDomain := range oldDomains {
		covered := false
		for _, newDomain := range newDomains {
			if domainPatternCovers(newDomain, oldDomain) {
				covered = true
				break
			}
		}
		if !covered {
			missing = append(missing, oldDomain)
		}
	}
	return missing
}

func sameDomainSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[string]struct{}, len(a))
	for _, domain := range a {
		set[domain] = struct{}{}
	}
	for _, domain := range b {
		if _, ok := set[domain]; !ok {
			return false
		}
	}
	return true
}

// selectUploadCertificate 选择可原位更新的已有自定义证书。
// 新证书必须覆盖旧证书的全部域名；若新证书域名更少或丢失了旧证书的域名则中止部署。
func selectUploadCertificate(certificates []*esa.ListCertificatesResponseBodyResult, newDomains []string) (*esa.ListCertificatesResponseBodyResult, error) {
	var selected *esa.ListCertificatesResponseBodyResult
	selectedExact := false
	selectedCount := -1
	selectedUpdateTime := ""
	for _, item := range certificates {
		if item == nil || tea.StringValue(item.Type) != "upload" || tea.StringValue(item.Id) == "" {
			continue
		}
		oldDomains := esaCertificateDomains(item)
		if len(oldDomains) == 0 || !domainsOverlap(newDomains, oldDomains) {
			continue
		}
		if missing := missingDomains(newDomains, oldDomains); len(missing) > 0 {
			name := tea.StringValue(item.Name)
			if name == "" {
				name = tea.StringValue(item.Id)
			}
			return nil, fmt.Errorf("新证书比已有上传证书“%s”少了域名：%s，已中止部署以避免减少原证书覆盖范围", name, strings.Join(missing, "、"))
		}
		exact := sameDomainSet(newDomains, oldDomains)
		updateTime := tea.StringValue(item.UpdateTime)
		better := selected == nil ||
			(exact && !selectedExact) ||
			(exact == selectedExact && (len(oldDomains) > selectedCount || (len(oldDomains) == selectedCount && updateTime > selectedUpdateTime)))
		if better {
			selected = item
			selectedExact = exact
			selectedCount = len(oldDomains)
			selectedUpdateTime = updateTime
		}
	}
	return selected, nil
}
