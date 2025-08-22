package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"bytes"

	"github.com/apimanagementclient/mcp-server/config"
	"github.com/apimanagementclient/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Authorizationservers_createorupdateHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		resourceGroupNameVal, ok := args["resourceGroupName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: resourceGroupName"), nil
		}
		resourceGroupName, ok := resourceGroupNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: resourceGroupName"), nil
		}
		serviceNameVal, ok := args["serviceName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: serviceName"), nil
		}
		serviceName, ok := serviceNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: serviceName"), nil
		}
		authsidVal, ok := args["authsid"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: authsid"), nil
		}
		authsid, ok := authsidVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: authsid"), nil
		}
		subscriptionIdVal, ok := args["subscriptionId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: subscriptionId"), nil
		}
		subscriptionId, ok := subscriptionIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: subscriptionId"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["api-version"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("api-version=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		// Create properly typed request body using the generated schema
		var requestBody models.OAuth2AuthorizationServerContract
		
		// Optimized: Single marshal/unmarshal with JSON tags handling field mapping
		if argsJSON, err := json.Marshal(args); err == nil {
			if err := json.Unmarshal(argsJSON, &requestBody); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to convert arguments to request type: %v", err)), nil
			}
		} else {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
		}
		
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to encode request body", err), nil
		}
		url := fmt.Sprintf("%s/subscriptions/%s/resourceGroups/%s/providers/Microsoft.ApiManagement/service/%s/authorizationServers/%s%s", cfg.BaseURL, resourceGroupName, serviceName, authsid, subscriptionId, queryString)
		req, err := http.NewRequest("PUT", url, bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		if cfg.BearerToken != "" {
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg.BearerToken))
		}
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.ErrorBodyContract
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateAuthorizationservers_createorupdateTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_subscriptions_subscriptionId_resourceGroups_resourceGroupName_providers_Microsoft_ApiManagement_service_serviceName_authorizationServers_authsid",
		mcp.WithDescription("Creates new authorization server or updates an existing authorization server."),
		mcp.WithString("resourceGroupName", mcp.Required(), mcp.Description("The name of the resource group.")),
		mcp.WithString("serviceName", mcp.Required(), mcp.Description("The name of the API Management service.")),
		mcp.WithString("authsid", mcp.Required(), mcp.Description("Identifier of the authorization server.")),
		mcp.WithString("api-version", mcp.Required(), mcp.Description("Version of the API to be used with the client request.")),
		mcp.WithString("subscriptionId", mcp.Required(), mcp.Description("Subscription credentials which uniquely identify Microsoft Azure subscription. The subscription ID forms part of the URI for every service call.")),
		mcp.WithString("resourceOwnerPassword", mcp.Description("Input parameter: Can be optionally specified when resource owner password grant type is supported by this authorization server. Default resource owner password.")),
		mcp.WithString("clientId", mcp.Required(), mcp.Description("Input parameter: Client or app id registered with this authorization server.")),
		mcp.WithArray("bearerTokenSendingMethods", mcp.Description("Input parameter: Specifies the mechanism by which access token is passed to the API. ")),
		mcp.WithString("resourceOwnerUsername", mcp.Description("Input parameter: Can be optionally specified when resource owner password grant type is supported by this authorization server. Default resource owner username.")),
		mcp.WithArray("clientAuthenticationMethod", mcp.Description("Input parameter: Method of authentication supported by the token endpoint of this authorization server. Possible values are Basic and/or Body. When Body is specified, client credentials and other parameters are passed within the request body in the application/x-www-form-urlencoded format.")),
		mcp.WithString("authorizationEndpoint", mcp.Required(), mcp.Description("Input parameter: OAuth authorization endpoint. See http://tools.ietf.org/html/rfc6749#section-3.2.")),
		mcp.WithArray("authorizationMethods", mcp.Description("Input parameter: HTTP verbs supported by the authorization endpoint. GET must be always present. POST is optional.")),
		mcp.WithString("clientSecret", mcp.Description("Input parameter: Client or app secret registered with this authorization server.")),
		mcp.WithString("id", mcp.Description("Input parameter: Uniquely identifies the authorization server within the current API Management service instance. The value is a valid relative URL in the format of /authorizationServers/{authsid} where {authsid} is an authorization server identifier.")),
		mcp.WithString("clientRegistrationEndpoint", mcp.Required(), mcp.Description("Input parameter: Optional reference to a page where client or app registration for this authorization server is performed. Contains absolute URL to entity being referenced.")),
		mcp.WithString("tokenEndpoint", mcp.Description("Input parameter: OAuth token endpoint. Contains absolute URI to entity being referenced.")),
		mcp.WithString("defaultScope", mcp.Description("Input parameter: Access token scope that is going to be requested by default. Can be overridden at the API level. Should be provided in the form of a string containing space-delimited values.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Input parameter: User-friendly authorization server name.")),
		mcp.WithString("description", mcp.Description("Input parameter: Description of the authorization server. Can contain HTML formatting tags.")),
		mcp.WithBoolean("supportState", mcp.Description("Input parameter: If true, authorization server will include state parameter from the authorization request to its response. Client may use state parameter to raise protocol security.")),
		mcp.WithArray("grantTypes", mcp.Required(), mcp.Description("Input parameter: Form of an authorization grant, which the client uses to request the access token.")),
		mcp.WithArray("tokenBodyParameters", mcp.Description("Input parameter: Additional parameters required by the token endpoint of this authorization server represented as an array of JSON objects with name and value string properties, i.e. {\"name\" : \"name value\", \"value\": \"a value\"}.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Authorizationservers_createorupdateHandler(cfg),
	}
}
