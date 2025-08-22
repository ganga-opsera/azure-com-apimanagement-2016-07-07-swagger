package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// SubscriptionKeyParameterNamesContract represents the SubscriptionKeyParameterNamesContract schema from the OpenAPI specification
type SubscriptionKeyParameterNamesContract struct {
	Query string `json:"query,omitempty"` // Subscription key query string parameter name.
	Header string `json:"header,omitempty"` // Subscription key header name.
}

// ApiContract represents the ApiContract schema from the OpenAPI specification
type ApiContract struct {
	Authenticationsettings AuthenticationSettingsContract `json:"authenticationSettings,omitempty"` // API Authentication Settings.
	Id string `json:"id,omitempty"` // API identifier path: /apis/{apiId}
	Name string `json:"name"` // API name.
	Protocols []string `json:"protocols"` // Describes on which protocols the operations in this API can be invoked.
	Description string `json:"description,omitempty"` // Description of the API. May include HTML formatting tags.
	Serviceurl string `json:"serviceUrl"` // Absolute URL of the backend service implementing this API.
	TypeField string `json:"type,omitempty"` // Type of API.
	Path string `json:"path"` // Relative URL uniquely identifying this API and all of its resource paths within the API Management service instance. It is appended to the API endpoint base URL specified during the service instance creation to form a public URL for this API.
	Subscriptionkeyparameternames SubscriptionKeyParameterNamesContract `json:"subscriptionKeyParameterNames,omitempty"` // Subscription key parameter names details.
}

// OpenidConnectProviderContract represents the OpenidConnectProviderContract schema from the OpenAPI specification
type OpenidConnectProviderContract struct {
	Clientsecret string `json:"clientSecret,omitempty"` // Client Secret of developer console which is the client application.
	Description string `json:"description,omitempty"` // User-friendly description of OpenID Connect Provider.
	Id string `json:"id,omitempty"` // OpenID Connect Provider identifier.
	Metadataendpoint string `json:"metadataEndpoint"` // Metadata endpoint URI.
	Name string `json:"name"` // User-friendly OpenID Connect Provider name.
	Clientid string `json:"clientId"` // Client ID of developer console which is the client application.
}

// IdentityProviderList represents the IdentityProviderList schema from the OpenAPI specification
type IdentityProviderList struct {
	Value []IdentityProviderContract `json:"value,omitempty"` // Identity Provider configuration values.
}

// SubscriptionContract represents the SubscriptionContract schema from the OpenAPI specification
type SubscriptionContract struct {
	Name string `json:"name,omitempty"` // The name of the subscription, or null if the subscription has no name.
	Secondarykey string `json:"secondaryKey,omitempty"` // Subscription secondary key.
	Statecomment string `json:"stateComment,omitempty"` // Optional subscription comment added by an administrator.
	Userid string `json:"userId,omitempty"` // The user resource identifier of the subscription owner. The value is a valid relative URL in the format of /users/{uid} where {uid} is a user identifier.
	Createddate string `json:"createdDate,omitempty"` // Subscription creation date. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	Enddate string `json:"endDate,omitempty"` // Date when subscription was cancelled or expired. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	Id string `json:"id,omitempty"` // Uniquely identifies the subscription within the current API Management service instance. The value is a valid relative URL in the format of /subscriptions/{sid} where {sid} is a subscription identifier.
	Notificationdate string `json:"notificationDate,omitempty"` // Upcoming subscription expiration notification date. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	Productid string `json:"productId,omitempty"` // The product resource identifier of the subscribed product. The value is a valid relative URL in the format of /products/{productId} where {productId} is a product identifier.
	Primarykey string `json:"primaryKey,omitempty"` // Subscription primary key.
	Startdate string `json:"startDate,omitempty"` // Subscription activation date. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	State string `json:"state,omitempty"` // Subscription state. Possible states are * active – the subscription is active, * suspended – the subscription is blocked, and the subscriber cannot call any APIs of the product, * submitted – the subscription request has been made by the developer, but has not yet been approved or rejected, * rejected – the subscription request has been denied by an administrator, * cancelled – the subscription has been cancelled by the developer or administrator, * expired – the subscription reached its expiration date and was deactivated.
	Expirationdate string `json:"expirationDate,omitempty"` // Subscription expiration date. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
}

// OAuth2AuthorizationServerContract represents the OAuth2AuthorizationServerContract schema from the OpenAPI specification
type OAuth2AuthorizationServerContract struct {
	Clientauthenticationmethod []string `json:"clientAuthenticationMethod,omitempty"` // Method of authentication supported by the token endpoint of this authorization server. Possible values are Basic and/or Body. When Body is specified, client credentials and other parameters are passed within the request body in the application/x-www-form-urlencoded format.
	Authorizationendpoint string `json:"authorizationEndpoint"` // OAuth authorization endpoint. See http://tools.ietf.org/html/rfc6749#section-3.2.
	Authorizationmethods []string `json:"authorizationMethods,omitempty"` // HTTP verbs supported by the authorization endpoint. GET must be always present. POST is optional.
	Clientsecret string `json:"clientSecret,omitempty"` // Client or app secret registered with this authorization server.
	Id string `json:"id,omitempty"` // Uniquely identifies the authorization server within the current API Management service instance. The value is a valid relative URL in the format of /authorizationServers/{authsid} where {authsid} is an authorization server identifier.
	Clientregistrationendpoint string `json:"clientRegistrationEndpoint"` // Optional reference to a page where client or app registration for this authorization server is performed. Contains absolute URL to entity being referenced.
	Tokenendpoint string `json:"tokenEndpoint,omitempty"` // OAuth token endpoint. Contains absolute URI to entity being referenced.
	Defaultscope string `json:"defaultScope,omitempty"` // Access token scope that is going to be requested by default. Can be overridden at the API level. Should be provided in the form of a string containing space-delimited values.
	Name string `json:"name"` // User-friendly authorization server name.
	Description string `json:"description,omitempty"` // Description of the authorization server. Can contain HTML formatting tags.
	Supportstate bool `json:"supportState,omitempty"` // If true, authorization server will include state parameter from the authorization request to its response. Client may use state parameter to raise protocol security.
	Granttypes []string `json:"grantTypes"` // Form of an authorization grant, which the client uses to request the access token.
	Tokenbodyparameters []TokenBodyParameterContract `json:"tokenBodyParameters,omitempty"` // Additional parameters required by the token endpoint of this authorization server represented as an array of JSON objects with name and value string properties, i.e. {"name" : "name value", "value": "a value"}.
	Resourceownerpassword string `json:"resourceOwnerPassword,omitempty"` // Can be optionally specified when resource owner password grant type is supported by this authorization server. Default resource owner password.
	Clientid string `json:"clientId"` // Client or app id registered with this authorization server.
	Bearertokensendingmethods []string `json:"bearerTokenSendingMethods,omitempty"` // Specifies the mechanism by which access token is passed to the API.
	Resourceownerusername string `json:"resourceOwnerUsername,omitempty"` // Can be optionally specified when resource owner password grant type is supported by this authorization server. Default resource owner username.
}

// CertificateCreateOrUpdateParameters represents the CertificateCreateOrUpdateParameters schema from the OpenAPI specification
type CertificateCreateOrUpdateParameters struct {
	Data string `json:"data"` // Base 64 encoded certificate using the application/x-pkcs12 representation.
	Password string `json:"password"` // Password for the Certificate
}

// QuotaCounterCollection represents the QuotaCounterCollection schema from the OpenAPI specification
type QuotaCounterCollection struct {
	Value []QuotaCounterContract `json:"value,omitempty"` // Quota counter values.
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
}

// PatchParameters represents the PatchParameters schema from the OpenAPI specification
type PatchParameters struct {
	Rawjson map[string]interface{} `json:"RawJson"` // json value.
}

// SubscriptionCollection represents the SubscriptionCollection schema from the OpenAPI specification
type SubscriptionCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []SubscriptionContract `json:"value,omitempty"` // Page values.
}

// ApiCollection represents the ApiCollection schema from the OpenAPI specification
type ApiCollection struct {
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []ApiContract `json:"value,omitempty"` // Page values.
	Count int64 `json:"count,omitempty"` // Total records count number.
}

// ParameterContract represents the ParameterContract schema from the OpenAPI specification
type ParameterContract struct {
	Defaultvalue string `json:"defaultValue,omitempty"` // Default parameter value.
	Description string `json:"description,omitempty"` // Parameter description.
	Name string `json:"name"` // Parameter name.
	Required bool `json:"required,omitempty"` // whether parameter is required or not.
	TypeField string `json:"type"` // Parameter type.
	Values []string `json:"values,omitempty"` // Parameter values.
}

// AuthenticationSettingsContract represents the AuthenticationSettingsContract schema from the OpenAPI specification
type AuthenticationSettingsContract struct {
	Oauth2 OAuth2AuthenticationSettingsContract `json:"oAuth2,omitempty"` // API OAuth2 Authentication settings details.
}

// BackendResponse represents the BackendResponse schema from the OpenAPI specification
type BackendResponse struct {
	Skipcertificatechainvalidation bool `json:"skipCertificateChainValidation,omitempty"` // Flag indicating whether SSL certificate chain validation should be skipped when using self-signed certificates for this backend host.
	Host string `json:"host"` // Host attribute of the backend. Host is a pure hostname without a port or suffix, for example backend.contoso.com. Must not be empty.
}

// OAuth2AuthorizationServerUpdateContract represents the OAuth2AuthorizationServerUpdateContract schema from the OpenAPI specification
type OAuth2AuthorizationServerUpdateContract struct {
	Supportstate bool `json:"supportState,omitempty"` // If true, authorization server will include state parameter from the authorization request to its response. Client may use state parameter to raise protocol security.
	Defaultscope string `json:"defaultScope,omitempty"` // Access token scope that is going to be requested by default. Can be overridden at the API level. Should be provided in the form of a string containing space-delimited values.
	Tokenendpoint string `json:"tokenEndpoint,omitempty"` // OAuth token endpoint. Contains absolute URI to entity being referenced.
	Authorizationmethods []string `json:"authorizationMethods,omitempty"` // HTTP verbs supported by the authorization endpoint. GET must be always present. POST is optional.
	Clientregistrationendpoint string `json:"clientRegistrationEndpoint,omitempty"` // Optional reference to a page where client or app registration for this authorization server is performed. Contains absolute URL to entity being referenced.
	Granttypes []string `json:"grantTypes,omitempty"` // Form of an authorization grant, which the client uses to request the access token.
	Resourceownerusername string `json:"resourceOwnerUsername,omitempty"` // Can be optionally specified when resource owner password grant type is supported by this authorization server. Default resource owner username.
	Resourceownerpassword string `json:"resourceOwnerPassword,omitempty"` // Can be optionally specified when resource owner password grant type is supported by this authorization server. Default resource owner password.
	Tokenbodyparameters []TokenBodyParameterContract `json:"tokenBodyParameters,omitempty"` // Additional parameters required by the token endpoint of this authorization server represented as an array of JSON objects with name and value string properties, i.e. {"name" : "name value", "value": "a value"}.
	Bearertokensendingmethods []string `json:"bearerTokenSendingMethods,omitempty"` // Specifies the mechanism by which access token is passed to the API.
	Clientid string `json:"clientId,omitempty"` // Client or app id registered with this authorization server.
	Clientauthenticationmethod []string `json:"clientAuthenticationMethod,omitempty"` // Method of authentication supported by the token endpoint of this authorization server. Possible values are Basic and/or Body. When Body is specified, client credentials and other parameters are passed within the request body in the application/x-www-form-urlencoded format.
	Authorizationendpoint string `json:"authorizationEndpoint,omitempty"` // OAuth authorization endpoint. See http://tools.ietf.org/html/rfc6749#section-3.2.
	Clientsecret string `json:"clientSecret,omitempty"` // Client or app secret registered with this authorization server.
	Description string `json:"description,omitempty"` // Description of the authorization server. Can contain HTML formatting tags.
	Name string `json:"name,omitempty"` // User-friendly authorization server name.
}

// PropertyCreateParameters represents the PropertyCreateParameters schema from the OpenAPI specification
type PropertyCreateParameters struct {
	Tags []string `json:"tags,omitempty"` // Optional tags that when provided can be used to filter the property list.
	Value string `json:"value"` // Value of the property. Can contain policy expressions. It may not be empty or consist only of whitespace.
	Name string `json:"name"` // Unique name of Property. It may contain only letters, digits, period, dash, and underscore characters.
	Secret bool `json:"secret,omitempty"` // Determines whether the value is a secret and should be encrypted or not. Default value is false.
}

// ProductCollection represents the ProductCollection schema from the OpenAPI specification
type ProductCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []ProductContract `json:"value,omitempty"` // Page values.
}

// PropertyUpdateParameters represents the PropertyUpdateParameters schema from the OpenAPI specification
type PropertyUpdateParameters struct {
	Name string `json:"name,omitempty"` // Unique name of Property. It may contain only letters, digits, period, dash, and underscore characters.
	Secret bool `json:"secret,omitempty"` // Determines whether the value is a secret and should be encrypted or not. Default value is false.
	Tags []string `json:"tags,omitempty"` // Optional tags that when provided can be used to filter the property list.
	Value string `json:"value,omitempty"` // Value of the property. Can contain policy expressions. It may not be empty or consist only of whitespace.
}

// SubscriptionUpdateParameters represents the SubscriptionUpdateParameters schema from the OpenAPI specification
type SubscriptionUpdateParameters struct {
	State string `json:"state,omitempty"` // Subscription state. Possible states are * active – the subscription is active, * suspended – the subscription is blocked, and the subscriber cannot call any APIs of the product, * submitted – the subscription request has been made by the developer, but has not yet been approved or rejected, * rejected – the subscription request has been denied by an administrator, * cancelled – the subscription has been cancelled by the developer or administrator, * expired – the subscription reached its expiration date and was deactivated.
	Statecomment string `json:"stateComment,omitempty"` // Comments describing subscription state change by the administrator.
	Userid string `json:"userId,omitempty"` // User identifier path: /users/{uid}
	Expirationdate string `json:"expirationDate,omitempty"` // New subscription expiration date.
	Name string `json:"name,omitempty"` // Subscription name.
	Primarykey string `json:"primaryKey,omitempty"` // Primary subscription key.
	Productid string `json:"productId,omitempty"` // Product identifier path: /products/{productId}
	Secondarykey string `json:"secondaryKey,omitempty"` // Secondary subscription key.
}

// PropertyCollection represents the PropertyCollection schema from the OpenAPI specification
type PropertyCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []PropertyContract `json:"value,omitempty"` // Page values.
}

// OperationResultContract represents the OperationResultContract schema from the OpenAPI specification
type OperationResultContract struct {
	Status string `json:"status,omitempty"` // Status of an async operation.
	Updated string `json:"updated,omitempty"` // Last update time of an async operation. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	ErrorField ErrorBodyContract `json:"error,omitempty"` // Error Body contract.
	Id string `json:"id,omitempty"` // Operation result identifier.
	Resultinfo string `json:"resultInfo,omitempty"` // Optional result info.
	Started string `json:"started,omitempty"` // Start time of an async operation. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
}

// ReportRecordContract represents the ReportRecordContract schema from the OpenAPI specification
type ReportRecordContract struct {
	Apitimemin float64 `json:"apiTimeMin,omitempty"` // Minimum time it took to process request.
	Callcountsuccess int `json:"callCountSuccess,omitempty"` // Number of successful calls.
	Servicetimeavg float64 `json:"serviceTimeAvg,omitempty"` // Average time it took to process request on backend.
	Subscriptionid string `json:"subscriptionId,omitempty"` // Subscription identifier path. /subscriptions/{subscriptionId}
	Callcountfailed int `json:"callCountFailed,omitempty"` // Number of calls failed due to proxy or backend errors.
	Name string `json:"name,omitempty"` // Name depending on report endpoint specifies product, API, operation or developer name.
	Productid string `json:"productId,omitempty"` // Product identifier path. /products/{productId}
	Servicetimemax float64 `json:"serviceTimeMax,omitempty"` // Maximum time it took to process request on backend.
	Timestamp string `json:"timestamp,omitempty"` // Start of aggregation period. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	Bandwidth int64 `json:"bandwidth,omitempty"` // Bandwidth consumed.
	Apitimeavg float64 `json:"apiTimeAvg,omitempty"` // Average time it took to process request.
	Cachehitcount int `json:"cacheHitCount,omitempty"` // Number of times when content was served from cache policy.
	Operationid string `json:"operationId,omitempty"` // Operation identifier path. /apis/{apiId}/operations/{operationId}
	Callcountother int `json:"callCountOther,omitempty"` // Number of other calls.
	Country string `json:"country,omitempty"` // Country to which this record data is related.
	Servicetimemin float64 `json:"serviceTimeMin,omitempty"` // Minimum time it took to process request on backend.
	Interval int64 `json:"interval,omitempty"` // Length of aggregation period.
	Callcounttotal int `json:"callCountTotal,omitempty"` // Total number of calls.
	Apiid string `json:"apiId,omitempty"` // API identifier path. /apis/{apiId}
	Callcountblocked int `json:"callCountBlocked,omitempty"` // Number of calls blocked due to invalid credentials.
	Apitimemax float64 `json:"apiTimeMax,omitempty"` // Maximum time it took to process request.
	Region string `json:"region,omitempty"` // Country region to which this record data is related.
	Cachemisscount int `json:"cacheMissCount,omitempty"` // Number of times content was fetched from backend.
	Userid string `json:"userId,omitempty"` // User identifier path. /users/{userId}
	Zip string `json:"zip,omitempty"` // Zip code to which this record data is related.
	Apiregion string `json:"apiRegion,omitempty"` // API region identifier.
}

// AccessInformationUpdateParameters represents the AccessInformationUpdateParameters schema from the OpenAPI specification
type AccessInformationUpdateParameters struct {
	Enabled bool `json:"enabled"` // Tenant access information of the API Management service.
}

// TokenBodyParameterContract represents the TokenBodyParameterContract schema from the OpenAPI specification
type TokenBodyParameterContract struct {
	Name string `json:"name"` // body parameter name.
	Value string `json:"value"` // body parameter value.
}

// GroupUpdateParameters represents the GroupUpdateParameters schema from the OpenAPI specification
type GroupUpdateParameters struct {
	Description string `json:"description,omitempty"` // Group description.
	Externalid string `json:"externalId,omitempty"` // Identifier for an external group.
	Name string `json:"name,omitempty"` // Group name.
	TypeField string `json:"type,omitempty"` // Group type.
}

// UserCollection represents the UserCollection schema from the OpenAPI specification
type UserCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []UserContract `json:"value,omitempty"` // Page values.
}

// LoggerCollection represents the LoggerCollection schema from the OpenAPI specification
type LoggerCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []LoggerResponse `json:"value,omitempty"` // Logger values.
}

// PropertyContract represents the PropertyContract schema from the OpenAPI specification
type PropertyContract struct {
	Id string `json:"id,omitempty"` // Uniquely identifies the property within the current API Management service instance. The value is a valid relative URL in the format of /properties/{propId} where {propId} is a property identifier.
	Name string `json:"name"` // Unique name of Property. It may contain only letters, digits, period, dash, and underscore characters.
	Secret bool `json:"secret,omitempty"` // Determines whether the value is a secret and should be encrypted or not. Default value is false.
	Tags []string `json:"tags,omitempty"` // Optional tags that when provided can be used to filter the property list.
	Value string `json:"value"` // Value of the property. Can contain policy expressions. It may not be empty or consist only of whitespace.
}

// IdentityProviderUpdateParameters represents the IdentityProviderUpdateParameters schema from the OpenAPI specification
type IdentityProviderUpdateParameters struct {
	Allowedtenants []string `json:"allowedTenants,omitempty"` // List of Allowed Tenants when configuring Azure Active Directory login.
	Clientid string `json:"clientId,omitempty"` // Client Id of the Application in the external Identity Provider. It is App ID for Facebook login, Client ID for Google login, App ID for Microsoft.
	Clientsecret string `json:"clientSecret,omitempty"` // Client secret of the Application in external Identity Provider, used to authenticate login request. For example, it is App Secret for Facebook login, API Key for Google login, Public Key for Microsoft.
}

// OperationCollection represents the OperationCollection schema from the OpenAPI specification
type OperationCollection struct {
	Value []OperationContract `json:"value,omitempty"` // Page values.
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
}

// QuotaCounterValueContract represents the QuotaCounterValueContract schema from the OpenAPI specification
type QuotaCounterValueContract struct {
	Callscount int `json:"callsCount,omitempty"` // Number of times Counter was called.
	Kbtransferred float64 `json:"kbTransferred,omitempty"` // Data Transferred in KiloBytes.
}

// LoggerUpdateParameters represents the LoggerUpdateParameters schema from the OpenAPI specification
type LoggerUpdateParameters struct {
	Isbuffered bool `json:"isBuffered,omitempty"` // whether records are buffered in the logger before publishing. Default is assumed to be true.
	TypeField string `json:"type"` // Logger type.
	Credentials map[string]interface{} `json:"credentials,omitempty"` // Logger credentials.
	Description string `json:"description,omitempty"` // Logger description.
}

// TenantLongRunningOperationResult represents the TenantLongRunningOperationResult schema from the OpenAPI specification
type TenantLongRunningOperationResult struct {
	Status string `json:"status,omitempty"` // Current status of the operation.
	Statuscode string `json:"statusCode,omitempty"`
	Operationstatuslink string `json:"operationStatusLink,omitempty"` // operation status link.
	Requestid string `json:"requestId,omitempty"`
	Retryafter int `json:"retryAfter,omitempty"` // The number of minutes to retry the operation after.
}

// RegionListResult represents the RegionListResult schema from the OpenAPI specification
type RegionListResult struct {
	Value []RegionContract `json:"value,omitempty"` // Lists of Regions.
}

// SaveConfigurationParameter represents the SaveConfigurationParameter schema from the OpenAPI specification
type SaveConfigurationParameter struct {
	Branch string `json:"branch"` // The name of the Git branch in which to commit the current configuration snapshot.
	Force bool `json:"force,omitempty"` // The value if true, the current configuration database is committed to the Git repository, even if the Git repository has newer changes that would be overwritten.
}

// UserContract represents the UserContract schema from the OpenAPI specification
type UserContract struct {
	Firstname string `json:"firstName,omitempty"` // First name.
	Id string `json:"id,omitempty"` // User identifier path.
	Identities []UserIdentityContract `json:"identities,omitempty"` // Collection of user identities.
	Lastname string `json:"lastName,omitempty"` // Last name.
	Note string `json:"note,omitempty"` // Administrator's note about given user.
	Registrationdate string `json:"registrationDate,omitempty"` // Date of user registration. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	State string `json:"state,omitempty"` // User state.
	Email string `json:"email,omitempty"` // Email address.
}

// TenantConfigurationSyncStateContract represents the TenantConfigurationSyncStateContract schema from the OpenAPI specification
type TenantConfigurationSyncStateContract struct {
	Branch string `json:"branch,omitempty"` // The name of Git branch.
	Commitid string `json:"commitId,omitempty"` // The latest commit Id.
	Configurationchangedate string `json:"configurationChangeDate,omitempty"` // The date of the latest configuration change. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	Isexport bool `json:"isExport,omitempty"` // value indicating if last sync was save (true) or deploy (false) operation.
	Isgitenabled bool `json:"isGitEnabled,omitempty"` // value indicating whether Git configuration access is enabled.
	Issynced bool `json:"isSynced,omitempty"` // value indicating if last synchronization was later than the configuration change.
	Syncdate string `json:"syncDate,omitempty"` // The date of the latest synchronization. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
}

// IdentityProviderContract represents the IdentityProviderContract schema from the OpenAPI specification
type IdentityProviderContract struct {
	Allowedtenants []string `json:"allowedTenants,omitempty"` // List of Allowed Tenants when configuring Azure Active Directory login.
	Clientid string `json:"clientId"` // Client Id of the Application in the external Identity Provider. It is App ID for Facebook login, Client ID for Google login, App ID for Microsoft.
	Clientsecret string `json:"clientSecret"` // Client secret of the Application in external Identity Provider, used to authenticate login request. For example, it is App Secret for Facebook login, API Key for Google login, Public Key for Microsoft.
	TypeField string `json:"type,omitempty"` // Identity Provider Type identifier.
}

// AccessInformationContract represents the AccessInformationContract schema from the OpenAPI specification
type AccessInformationContract struct {
	Id string `json:"id,omitempty"` // Identifier.
	Primarykey string `json:"primaryKey,omitempty"` // Primary access key.
	Secondarykey string `json:"secondaryKey,omitempty"` // Secondary access key.
	Enabled bool `json:"enabled,omitempty"` // Tenant access information of the API Management service.
}

// BackendContract represents the BackendContract schema from the OpenAPI specification
type BackendContract struct {
	Host string `json:"host"` // Host attribute of the backend. Host is a pure hostname without a port or suffix, for example backend.contoso.com. Must not be empty.
	Skipcertificatechainvalidation bool `json:"skipCertificateChainValidation,omitempty"` // Flag indicating whether SSL certificate chain validation should be skipped when using self-signed certificates for this backend host.
}

// OAuth2AuthenticationSettingsContract represents the OAuth2AuthenticationSettingsContract schema from the OpenAPI specification
type OAuth2AuthenticationSettingsContract struct {
	Authorizationserverid string `json:"authorizationServerId,omitempty"` // OAuth authorization server identifier.
	Scope string `json:"scope,omitempty"` // operations scope.
}

// OpenidConnectProviderCreateContract represents the OpenidConnectProviderCreateContract schema from the OpenAPI specification
type OpenidConnectProviderCreateContract struct {
	Clientsecret string `json:"clientSecret,omitempty"` // Client Secret of developer console which is the client application.
	Description string `json:"description,omitempty"` // User-friendly description of OpenID Connect Provider.
	Metadataendpoint string `json:"metadataEndpoint"` // Metadata endpoint URI.
	Name string `json:"name"` // User-friendly OpenID Connect Provider name.
	Clientid string `json:"clientId"` // Client ID of developer console which is the client application.
}

// UserUpdateParameters represents the UserUpdateParameters schema from the OpenAPI specification
type UserUpdateParameters struct {
	Email string `json:"email,omitempty"` // Email address.
	Firstname string `json:"firstName,omitempty"` // First name.
	Lastname string `json:"lastName,omitempty"` // Last name.
	Note string `json:"note,omitempty"` // Note about user.
	Password string `json:"password,omitempty"` // Password.
	State string `json:"state,omitempty"` // Account state.
}

// BackendUpdateParameters represents the BackendUpdateParameters schema from the OpenAPI specification
type BackendUpdateParameters struct {
	Host string `json:"host,omitempty"` // Host attribute of the backend. Host is a pure hostname without a port or suffix, for example backend.contoso.com. Must not be empty.
	Skipcertificatechainvalidation bool `json:"skipCertificateChainValidation,omitempty"` // Flag indicating whether SSL certificate chain validation should be skipped when using self-signed certificates for this backend host.
}

// BackendCollection represents the BackendCollection schema from the OpenAPI specification
type BackendCollection struct {
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []BackendResponse `json:"value,omitempty"` // Backend values.
	Count int64 `json:"count,omitempty"` // Total records count number.
}

// ApiExportResult represents the ApiExportResult schema from the OpenAPI specification
type ApiExportResult struct {
	Requestid string `json:"requestId,omitempty"`
	Statuscode string `json:"statusCode,omitempty"`
	Content string `json:"content,omitempty"` // Response content bytes.
}

// AuthorizationServerCollection represents the AuthorizationServerCollection schema from the OpenAPI specification
type AuthorizationServerCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []OAuth2AuthorizationServerContract `json:"value,omitempty"` // Page values.
}

// ProductUpdateParameters represents the ProductUpdateParameters schema from the OpenAPI specification
type ProductUpdateParameters struct {
	Terms string `json:"terms,omitempty"` // Product terms and conditions. Developer will have to accept these terms before he's allowed to call product API.
	Approvalrequired bool `json:"approvalRequired,omitempty"` // whether subscription approval is required. If false, new subscriptions will be approved automatically enabling developers to call the product’s APIs immediately after subscribing. If true, administrators must manually approve the subscription before the developer can any of the product’s APIs. Can be present only if subscriptionRequired property is present and has a value of false.
	Description string `json:"description,omitempty"` // Product description.
	Name string `json:"name,omitempty"` // Product name.
	State string `json:"state,omitempty"` // whether product is published or not. Published products are discoverable by users of developer portal. Non published products are visible only to administrators.
	Subscriptionrequired bool `json:"subscriptionRequired,omitempty"` // whether a product subscription is required for accessing APIs included in this product. If true, the product is referred to as "protected" and a valid subscription key is required for a request to an API included in the product to succeed. If false, the product is referred to as "open" and requests to an API included in the product can be made without a subscription key. If property is omitted when creating a new product it's value is assumed to be true.
	Subscriptionslimit int `json:"subscriptionsLimit,omitempty"` // whether the number of subscriptions a user can have to this product at the same time. Set to null or omit to allow unlimited per user subscriptions. Can be present only if subscriptionRequired property is present and has a value of false.
}

// ProductContract represents the ProductContract schema from the OpenAPI specification
type ProductContract struct {
	Terms string `json:"terms,omitempty"` // Product terms of use. Developers trying to subscribe to the product will be presented and required to accept these terms before they can complete the subscription process.
	Approvalrequired bool `json:"approvalRequired,omitempty"` // whether subscription approval is required. If false, new subscriptions will be approved automatically enabling developers to call the product’s APIs immediately after subscribing. If true, administrators must manually approve the subscription before the developer can any of the product’s APIs. Can be present only if subscriptionRequired property is present and has a value of false.
	Description string `json:"description,omitempty"` // Product description. May include HTML formatting tags.
	Id string `json:"id,omitempty"` // Uniquely identifies the product within the current API Management service instance. The value is a valid relative URL in the format of /products/{productId} where {productId} is a product identifier.
	Name string `json:"name"` // Product name.
	State string `json:"state,omitempty"` // whether product is published or not. Published products are discoverable by users of developer portal. Non published products are visible only to administrators. Default state of Product is NotPublished.
	Subscriptionrequired bool `json:"subscriptionRequired,omitempty"` // Whether a product subscription is required for accessing APIs included in this product. If true, the product is referred to as "protected" and a valid subscription key is required for a request to an API included in the product to succeed. If false, the product is referred to as "open" and requests to an API included in the product can be made without a subscription key. If property is omitted when creating a new product it's value is assumed to be true.
	Subscriptionslimit int `json:"subscriptionsLimit,omitempty"` // Whether the number of subscriptions a user can have to this product at the same time. Set to null or omit to allow unlimited per user subscriptions. Can be present only if subscriptionRequired property is present and has a value of false.
}

// CertificateContract represents the CertificateContract schema from the OpenAPI specification
type CertificateContract struct {
	Expirationdate string `json:"expirationDate"` // Expiration date of the certificate. The date conforms to the following format: `yyyy-MM-ddTHH:mm:ssZ` as specified by the ISO 8601 standard.
	Id string `json:"id,omitempty"` // Certificate identifier path: /certificates/{certificateId}
	Subject string `json:"subject"` // Subject attribute of the certificate.
	Thumbprint string `json:"thumbprint"` // Thumbprint of the certificate.
}

// GroupCollection represents the GroupCollection schema from the OpenAPI specification
type GroupCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []GroupContract `json:"value,omitempty"` // Page values.
}

// UserCreateParameters represents the UserCreateParameters schema from the OpenAPI specification
type UserCreateParameters struct {
	Lastname string `json:"lastName"` // Last name.
	Note string `json:"note,omitempty"` // Optional note about a user set by the administrator.
	Password string `json:"password"` // User Password.
	State string `json:"state,omitempty"` // Account state. Specifies whether the user is active or not. Blocked users are unable to sign into the developer portal or call any APIs of subscribed products. Default state is Active.
	Email string `json:"email"` // Email address. Must not be empty and must be unique within the service instance.
	Firstname string `json:"firstName"` // First name.
}

// RepresentationContract represents the RepresentationContract schema from the OpenAPI specification
type RepresentationContract struct {
	Contenttype string `json:"contentType"` // Specifies a registered or custom content type for this representation, e.g. application/xml.
	Sample string `json:"sample,omitempty"` // An example of the representation.
}

// LoggerResponse represents the LoggerResponse schema from the OpenAPI specification
type LoggerResponse struct {
	TypeField string `json:"type"` // Logger type.
	Credentials map[string]interface{} `json:"credentials"` // The name and SendRule connection string of the event hub.
	Description string `json:"description,omitempty"` // Logger description.
	Id string `json:"id,omitempty"` // Uniquely identifies the logger within the current API Management service instance. The value is a valid relative URL in the format of /loggers/{loggerId} where {loggerId} is a logger identifier.
	Isbuffered bool `json:"isBuffered,omitempty"` // Whether records are buffered in the logger before publishing. Default is assumed to be true.
}

// OpenidConnectProviderUpdateContract represents the OpenidConnectProviderUpdateContract schema from the OpenAPI specification
type OpenidConnectProviderUpdateContract struct {
	Clientid string `json:"clientId,omitempty"` // Client ID of developer console which is the client application.
	Clientsecret string `json:"clientSecret,omitempty"` // Client Secret of developer console which is the client application.
	Description string `json:"description,omitempty"` // User-friendly description of OpenID Connect Provider.
	Metadataendpoint string `json:"metadataEndpoint,omitempty"` // Metadata endpoint URI.
	Name string `json:"name,omitempty"` // User-friendly OpenID Connect Provider name.
}

// LoggerCreateParameters represents the LoggerCreateParameters schema from the OpenAPI specification
type LoggerCreateParameters struct {
	Isbuffered bool `json:"isBuffered,omitempty"` // Whether records are buffered in the logger before publishing. Default is assumed to be true.
	TypeField string `json:"type"` // Logger type.
	Credentials map[string]interface{} `json:"credentials"` // The name and SendRule connection string of the event hub.
	Description string `json:"description,omitempty"` // Logger description.
}

// GroupCreateParameters represents the GroupCreateParameters schema from the OpenAPI specification
type GroupCreateParameters struct {
	Description string `json:"description,omitempty"` // Group description.
	Externalid string `json:"externalId,omitempty"` // Identifier for an external group.
	Name string `json:"name"` // Group name.
	TypeField string `json:"type,omitempty"` // Group type.
}

// DeployConfigurationParameters represents the DeployConfigurationParameters schema from the OpenAPI specification
type DeployConfigurationParameters struct {
	Branch string `json:"branch"` // The name of the Git branch from which the configuration is to be deployed to the configuration database.
	Force bool `json:"force,omitempty"` // The value enforcing deleting subscriptions to products that are deleted in this update.
}

// ErrorFieldContract represents the ErrorFieldContract schema from the OpenAPI specification
type ErrorFieldContract struct {
	Target string `json:"target,omitempty"` // Property name.
	Code string `json:"code,omitempty"` // Property level error code.
	Message string `json:"message,omitempty"` // Human-readable representation of property-level error.
}

// GenerateSsoUrlResult represents the GenerateSsoUrlResult schema from the OpenAPI specification
type GenerateSsoUrlResult struct {
	Value string `json:"value,omitempty"` // Redirect Url containing the SSO URL value.
}

// ReportCollection represents the ReportCollection schema from the OpenAPI specification
type ReportCollection struct {
	Value []ReportRecordContract `json:"value,omitempty"` // Page values.
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
}

// OpenIdConnectProviderCollection represents the OpenIdConnectProviderCollection schema from the OpenAPI specification
type OpenIdConnectProviderCollection struct {
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []OpenidConnectProviderContract `json:"value,omitempty"` // Page values.
	Count int64 `json:"count,omitempty"` // Total records count number.
}

// SubscriptionCreateParameters represents the SubscriptionCreateParameters schema from the OpenAPI specification
type SubscriptionCreateParameters struct {
	State string `json:"state,omitempty"` // Initial subscription state. If no value is specified, subscription is created with Submitted state. Possible states are * active – the subscription is active, * suspended – the subscription is blocked, and the subscriber cannot call any APIs of the product, * submitted – the subscription request has been made by the developer, but has not yet been approved or rejected, * rejected – the subscription request has been denied by an administrator, * cancelled – the subscription has been cancelled by the developer or administrator, * expired – the subscription reached its expiration date and was deactivated.
	Userid string `json:"userId"` // User (user id path) for whom subscription is being created in form /users/{uid}
	Name string `json:"name"` // Subscription name.
	Primarykey string `json:"primaryKey,omitempty"` // Primary subscription key. If not specified during request key will be generated automatically.
	Productid string `json:"productId"` // Product (product id path) for which subscription is being created in form /products/{productId}
	Secondarykey string `json:"secondaryKey,omitempty"` // Secondary subscription key. If not specified during request key will be generated automatically.
}

// UserIdentityContract represents the UserIdentityContract schema from the OpenAPI specification
type UserIdentityContract struct {
	Id string `json:"id,omitempty"` // Identifier value within provider.
	Provider string `json:"provider,omitempty"` // Identity provider name.
}

// CertificateCollection represents the CertificateCollection schema from the OpenAPI specification
type CertificateCollection struct {
	Count int64 `json:"count,omitempty"` // Total records count number.
	Nextlink string `json:"nextLink,omitempty"` // Next page link if any.
	Value []CertificateContract `json:"value,omitempty"` // Page values.
}

// RegionContract represents the RegionContract schema from the OpenAPI specification
type RegionContract struct {
	Ismasterregion bool `json:"isMasterRegion"` // whether Region is the master region.
	Name string `json:"name"` // Region name.
}

// ResultContract represents the ResultContract schema from the OpenAPI specification
type ResultContract struct {
	Description string `json:"description,omitempty"` // Operation response description.
	Representations []RepresentationContract `json:"representations,omitempty"` // Collection of operation response representations.
	Statuscode int `json:"statusCode"` // Operation response HTTP status code.
}

// OperationContract represents the OperationContract schema from the OpenAPI specification
type OperationContract struct {
	Description string `json:"description,omitempty"` // Description of the operation. May include HTML formatting tags.
	Id string `json:"id,omitempty"` // Uniquely identifies the operation within the current API Management service instance. The value is a valid relative URL in the format of /apis/{aid}/operations/{id} where {aid} is an API identifier and {id} is an operation identifier.
	Method string `json:"method"` // A Valid HTTP Operation Method. Typical Http Methods like GET, PUT, POST but not limited by only them.
	Name string `json:"name"` // Operation Name.
	Request RequestContract `json:"request,omitempty"` // Operation request details.
	Responses []ResultContract `json:"responses,omitempty"` // Array of Operation responses.
	Templateparameters []ParameterContract `json:"templateParameters,omitempty"` // Collection of URL template parameters.
	Urltemplate string `json:"urlTemplate"` // Relative URL template identifying the target resource for this operation. May include parameters. Example: /customers/{cid}/orders/{oid}/?date={date}
}

// PolicySnippetContract represents the PolicySnippetContract schema from the OpenAPI specification
type PolicySnippetContract struct {
	Scope string `json:"scope,omitempty"` // Snippet scope.
	Tooltip string `json:"toolTip,omitempty"` // Snippet toolTip.
	Content string `json:"content,omitempty"` // Snippet content.
	Name string `json:"name,omitempty"` // Snippet name.
}

// GroupContract represents the GroupContract schema from the OpenAPI specification
type GroupContract struct {
	Name string `json:"name"` // Group name.
	TypeField string `json:"type,omitempty"` // Group type.
	Builtin bool `json:"builtIn,omitempty"` // true if the group is one of the three system groups (Administrators, Developers, or Guests); otherwise false.
	Description string `json:"description,omitempty"` // Group description. Can contain HTML formatting tags.
	Externalid string `json:"externalId,omitempty"` // For external groups, this property contains the id of the group from the external identity provider, e.g. Azure Active Directory; otherwise the value is null.
	Id string `json:"id,omitempty"` // Uniquely identifies the group within the current API Management service instance. The value is a valid relative URL in the format of /groups/{groupId} where {groupId} is a group identifier.
}

// QuotaCounterContract represents the QuotaCounterContract schema from the OpenAPI specification
type QuotaCounterContract struct {
	Callscount int `json:"callsCount,omitempty"` // Number of times Counter was called.
	Kbtransferred float64 `json:"kbTransferred,omitempty"` // Data Transferred in KiloBytes.
}

// RequestContract represents the RequestContract schema from the OpenAPI specification
type RequestContract struct {
	Description string `json:"description,omitempty"` // Operation request description.
	Headers []ParameterContract `json:"headers,omitempty"` // Collection of operation request headers.
	Queryparameters []ParameterContract `json:"queryParameters,omitempty"` // Collection of operation request query parameters.
	Representations []RepresentationContract `json:"representations,omitempty"` // Collection of operation request representations.
}

// ErrorBodyContract represents the ErrorBodyContract schema from the OpenAPI specification
type ErrorBodyContract struct {
	Code string `json:"code,omitempty"` // Service-defined error code. This code serves as a sub-status for the HTTP error code specified in the response.
	Details []ErrorFieldContract `json:"details,omitempty"` // The list of invalid fields send in request, in case of validation error.
	Message string `json:"message,omitempty"` // Human-readable representation of the error.
}
