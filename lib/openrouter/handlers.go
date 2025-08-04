package openrouter

import (
	"log"
	"net/http"

	"github.com/openshieldai/openshield/lib/openai"
	"github.com/openshieldai/openshield/lib/provider"

	"github.com/openshieldai/openshield/lib"
)

const OSCacheStatusHeader = "OS-Cache-Status"

var openrouterProvider provider.Provider

func InitOpenRouterProvider() {
	config := lib.GetConfig()
	openrouterProvider = openai.NewOpenAIProvider(
		config.Secrets.OpenRouterApiKey,
		config.Providers.OpenRouter.BaseUrl,
	)
}

func ChatCompletionHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Starting OpenRouter ChatCompletionHandler")

	if openrouterProvider == nil {
		InitOpenRouterProvider()
	}

	req, ctx, productID, ok := provider.HandleCommonRequestLogic(w, r, "openrouter")
	if !ok {
		log.Println("Request blocked or error occurred, skipping API call")
		return
	}

	provider.HandleAPICallAndResponse(w, r, ctx, req, productID, openrouterProvider)

	log.Println("OpenRouter ChatCompletionHandler completed successfully")
}