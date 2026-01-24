// Package network provides network configuration for Minecraft servers.
// Currently contains placeholder implementations.
package network

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Firewall provides firewall management operations.
type Firewall struct{}

// NewFirewall creates a new firewall manager.
func NewFirewall() *Firewall {
	return &Firewall{}
}

// AllowPort opens a port in the firewall.
// TODO: Implement using ufw (Linux) or Windows Firewall API.
func (f *Firewall) AllowPort(port int) error {
	// Placeholder - actual implementation would:
	// Linux: sudo ufw allow <port>/tcp
	// Windows: netsh advfirewall firewall add rule name="MC Server" dir=in action=allow protocol=tcp localport=<port>
	return nil
}

// RemovePort removes a port rule from the firewall.
func (f *Firewall) RemovePort(port int) error {
	return nil
}

// CheckPort checks if a port is available for binding.
func (f *Firewall) CheckPort(port int) (bool, error) {
	// In a real implementation, we'd try to bind to the port
	// For now, assume all ports are available
	return true, nil
}

// DNS provides DNS configuration operations.
type DNS struct {
	CloudflareToken string
	ZoneID          string
	BaseDomain      string
	RecordType      string // "A" or "AAAA"
	Proxied         bool
}

// NewDNS creates a new DNS manager.
func NewDNS() *DNS {
	return &DNS{
		RecordType: "A", // Default to A record
	}
}

// Configure sets up the Cloudflare credentials and settings.
func (d *DNS) Configure(token, zoneID, baseDomain, recordType string, proxied bool) {
	d.CloudflareToken = token
	d.ZoneID = zoneID
	d.BaseDomain = baseDomain
	d.RecordType = recordType
	d.Proxied = proxied
}

// cloudflareRequest represents a DNS record request to Cloudflare.
type cloudflareRequest struct {
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
}

// CreateRecord creates or updates a DNS record via Cloudflare API.
func (d *DNS) CreateRecord(subdomain, ip string) error {
	if d.CloudflareToken == "" || d.ZoneID == "" {
		return fmt.Errorf("cloudflare not configured: missing token or zone ID")
	}

	// Build the full domain name
	domain := subdomain
	if d.BaseDomain != "" && subdomain != "" {
		domain = subdomain + "." + d.BaseDomain
	} else if d.BaseDomain != "" {
		domain = d.BaseDomain
	}

	recordType := d.RecordType
	if recordType == "" {
		recordType = "A"
	}

	// Create the request body
	reqBody := cloudflareRequest{
		Type:    recordType,
		Name:    domain,
		Content: ip,
		TTL:     1, // Auto TTL
		Proxied: d.Proxied,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// First, try to find existing record
	existingID, err := d.findRecord(domain, recordType)
	if err != nil {
		return fmt.Errorf("failed to check existing record: %w", err)
	}

	var req *http.Request
	if existingID != "" {
		// Update existing record
		url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records/%s", d.ZoneID, existingID)
		req, err = http.NewRequest("PUT", url, strings.NewReader(string(jsonBody)))
	} else {
		// Create new record
		url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", d.ZoneID)
		req, err = http.NewRequest("POST", url, strings.NewReader(string(jsonBody)))
	}
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+d.CloudflareToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cloudflare API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cloudflare API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// cloudflareListResponse represents a Cloudflare API list response.
type cloudflareListResponse struct {
	Success bool `json:"success"`
	Result  []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"result"`
}

// findRecord searches for an existing DNS record.
func (d *DNS) findRecord(domain, recordType string) (string, error) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records?type=%s&name=%s",
		d.ZoneID, recordType, domain)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+d.CloudflareToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", nil // No existing record
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result cloudflareListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Success && len(result.Result) > 0 {
		return result.Result[0].ID, nil
	}

	return "", nil
}

// DeleteRecord removes a DNS record.
func (d *DNS) DeleteRecord(domain string) error {
	if d.CloudflareToken == "" || d.ZoneID == "" {
		return fmt.Errorf("cloudflare not configured")
	}

	recordID, err := d.findRecord(domain, d.RecordType)
	if err != nil {
		return fmt.Errorf("failed to find record: %w", err)
	}
	if recordID == "" {
		return nil // Record doesn't exist
	}

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records/%s", d.ZoneID, recordID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+d.CloudflareToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cloudflare API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cloudflare API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetPublicIP returns the server's public IP address using ipify.org.
func GetPublicIP() (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get("https://api.ipify.org")
	if err != nil {
		return "", fmt.Errorf("failed to get public IP: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	ip := strings.TrimSpace(string(body))
	if ip == "" {
		return "", fmt.Errorf("received empty IP address")
	}

	return ip, nil
}

// NetworkConfig holds network configuration.
type NetworkConfig struct {
	Port   int
	DNS    string
	Public bool
}

// Setup configures network settings for a world.
// This is the main entry point for network configuration.
func Setup(cfg NetworkConfig) error {
	fw := NewFirewall()

	// Open port in firewall if public
	if cfg.Public {
		if err := fw.AllowPort(cfg.Port); err != nil {
			return fmt.Errorf("failed to configure firewall: %w", err)
		}
	}

	// Configure DNS if provided
	if cfg.DNS != "" {
		dns := NewDNS()
		ip, err := GetPublicIP()
		if err != nil {
			return fmt.Errorf("failed to get public IP: %w", err)
		}
		if err := dns.CreateRecord(cfg.DNS, ip); err != nil {
			return fmt.Errorf("failed to configure DNS: %w", err)
		}
	}

	return nil
}
