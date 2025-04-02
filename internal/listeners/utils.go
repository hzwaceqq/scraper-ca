package listeners

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

type Blockchain string

const (
	Solana Blockchain = "solana"
	BSC    Blockchain = "bsc"
)

var (
	solanaAddressRegex = regexp.MustCompile(`[1-9A-HJ-NP-Za-km-z]{32,44}`)
	bscAddressRegex    = regexp.MustCompile(`0x[0-9a-fA-F]{40}`)

	dexscreenerRegex = regexp.MustCompile(`dexscreener\.com/(solana|bsc)/([\w]+)`)
)

type DexScreenerResponse struct {
	Pairs []struct {
		BaseToken struct {
			Address string `json:"address"`
		} `json:"baseToken"`
		ChainId string `json:"chainId"`
	} `json:"pairs"`
}

func DetectBlockchain(address string) Blockchain {
	if bscAddressRegex.MatchString(address) {
		return BSC
	}
	return Solana
}

func ExtractPairInfo(url string) (Blockchain, string, error) {
	if strings.Contains(url, "dexscreener.com") {
		matches := dexscreenerRegex.FindStringSubmatch(url)
		if len(matches) < 3 {
			return "", "", fmt.Errorf("invalid DexScreener URL")
		}
		chain := Blockchain(matches[1])
		return chain, matches[2], nil
	}

	return "", "", fmt.Errorf("unsupported DEX")
}

func GetTokenAddress(chain Blockchain, pairID string) (string, error) {
	apiURL := fmt.Sprintf("https://api.dexscreener.com/latest/dex/pairs/%s/%s", chain, pairID)
	resp, err := http.Get(apiURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result DexScreenerResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if len(result.Pairs) == 0 || result.Pairs[0].BaseToken.Address == "" {
		return "", fmt.Errorf("token address not found in response")
	}

	return result.Pairs[0].BaseToken.Address, nil
}
