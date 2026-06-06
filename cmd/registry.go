package cmd

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

type RegistryResponse struct {
	Versions []struct {
		Version string `json:"version"`
	} `json:"versions"`
}

func getLatestVersion(providerName string) string {

	// extract provider name from the provider string
	// check if the provider string is in the format "namespace/provider"
	parts := strings.Split(providerName, "/")
	if len(parts) != 2 {
		log.Fatalf("Invalid provider name '%s'. Expected format 'namespace/provider'", providerName)
	}
	providerNamespace := parts[0]
	providerNameOnly := parts[1]

	url := "https://registry.terraform.io/v1/providers/" + providerNamespace + "/" + providerNameOnly + "/versions"

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	var result RegistryResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal(err)
	}

	latestVersion := result.Versions[len(result.Versions)-1].Version

	return latestVersion
}
