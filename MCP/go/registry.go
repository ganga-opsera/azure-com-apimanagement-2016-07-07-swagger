package main

import (
	"github.com/apimanagementclient/mcp-server/config"
	"github.com/apimanagementclient/mcp-server/models"
	tools_tenantaccessgit "github.com/apimanagementclient/mcp-server/tools/tenantaccessgit"
	tools_useridentities "github.com/apimanagementclient/mcp-server/tools/useridentities"
	tools_property "github.com/apimanagementclient/mcp-server/tools/property"
	tools_products "github.com/apimanagementclient/mcp-server/tools/products"
	tools_productgroups "github.com/apimanagementclient/mcp-server/tools/productgroups"
	tools_users "github.com/apimanagementclient/mcp-server/tools/users"
	tools_apioperations "github.com/apimanagementclient/mcp-server/tools/apioperations"
	tools_identityprovider "github.com/apimanagementclient/mcp-server/tools/identityprovider"
	tools_identityproviders "github.com/apimanagementclient/mcp-server/tools/identityproviders"
	tools_quotabyperiodkeys "github.com/apimanagementclient/mcp-server/tools/quotabyperiodkeys"
	tools_subscriptions "github.com/apimanagementclient/mcp-server/tools/subscriptions"
	tools_openidconnectproviders "github.com/apimanagementclient/mcp-server/tools/openidconnectproviders"
	tools_regions "github.com/apimanagementclient/mcp-server/tools/regions"
	tools_groupusers "github.com/apimanagementclient/mcp-server/tools/groupusers"
	tools_quotabycounterkeys "github.com/apimanagementclient/mcp-server/tools/quotabycounterkeys"
	tools_apiproducts "github.com/apimanagementclient/mcp-server/tools/apiproducts"
	tools_certificates "github.com/apimanagementclient/mcp-server/tools/certificates"
	tools_reports "github.com/apimanagementclient/mcp-server/tools/reports"
	tools_authorizationservers "github.com/apimanagementclient/mcp-server/tools/authorizationservers"
	tools_tenantaccess "github.com/apimanagementclient/mcp-server/tools/tenantaccess"
	tools_backends "github.com/apimanagementclient/mcp-server/tools/backends"
	tools_tenantconfiguration "github.com/apimanagementclient/mcp-server/tools/tenantconfiguration"
	tools_productsubscriptions "github.com/apimanagementclient/mcp-server/tools/productsubscriptions"
	tools_loggers "github.com/apimanagementclient/mcp-server/tools/loggers"
	tools_apis "github.com/apimanagementclient/mcp-server/tools/apis"
	tools_usersubscriptions "github.com/apimanagementclient/mcp-server/tools/usersubscriptions"
	tools_tenantconfigurationsyncstate "github.com/apimanagementclient/mcp-server/tools/tenantconfigurationsyncstate"
	tools_groups "github.com/apimanagementclient/mcp-server/tools/groups"
	tools_productapis "github.com/apimanagementclient/mcp-server/tools/productapis"
	tools_usergroups "github.com/apimanagementclient/mcp-server/tools/usergroups"
	tools_policysnippets "github.com/apimanagementclient/mcp-server/tools/policysnippets"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_tenantaccessgit.CreateTenantaccessgit_getTool(cfg),
		tools_useridentities.CreateUseridentities_listbyuserTool(cfg),
		tools_tenantaccessgit.CreateTenantaccessgit_regeneratesecondarykeyTool(cfg),
		tools_property.CreateProperty_listbyserviceTool(cfg),
		tools_products.CreateProducts_deleteTool(cfg),
		tools_products.CreateProducts_getTool(cfg),
		tools_products.CreateProducts_updateTool(cfg),
		tools_products.CreateProducts_createorupdateTool(cfg),
		tools_productgroups.CreateProductgroups_removeTool(cfg),
		tools_productgroups.CreateProductgroups_addTool(cfg),
		tools_users.CreateUsers_listbyserviceTool(cfg),
		tools_users.CreateUsers_updateTool(cfg),
		tools_users.CreateUsers_createorupdateTool(cfg),
		tools_users.CreateUsers_deleteTool(cfg),
		tools_users.CreateUsers_getTool(cfg),
		tools_apioperations.CreateApioperations_listbyapiTool(cfg),
		tools_identityprovider.CreateIdentityproviders_deleteTool(cfg),
		tools_identityprovider.CreateIdentityproviders_getTool(cfg),
		tools_identityproviders.CreateIdentityproviders_updateTool(cfg),
		tools_identityprovider.CreateIdentityproviders_createorupdateTool(cfg),
		tools_quotabyperiodkeys.CreateQuotabyperiodkeys_getTool(cfg),
		tools_quotabyperiodkeys.CreateQuotabyperiodkeys_updateTool(cfg),
		tools_productgroups.CreateProductgroups_listbyproductTool(cfg),
		tools_subscriptions.CreateSubscriptions_regenerateprimarykeyTool(cfg),
		tools_openidconnectproviders.CreateOpenidconnectproviders_deleteTool(cfg),
		tools_openidconnectproviders.CreateOpenidconnectproviders_getTool(cfg),
		tools_openidconnectproviders.CreateOpenidconnectproviders_updateTool(cfg),
		tools_openidconnectproviders.CreateOpenidconnectproviders_createorupdateTool(cfg),
		tools_tenantaccessgit.CreateTenantaccessgit_regenerateprimarykeyTool(cfg),
		tools_regions.CreateRegions_listbyserviceTool(cfg),
		tools_groupusers.CreateGroupusers_removeTool(cfg),
		tools_groupusers.CreateGroupusers_addTool(cfg),
		tools_quotabycounterkeys.CreateQuotabycounterkeys_listbyserviceTool(cfg),
		tools_quotabycounterkeys.CreateQuotabycounterkeys_updateTool(cfg),
		tools_apiproducts.CreateApiproducts_listbyapiTool(cfg),
		tools_certificates.CreateCertificates_listbyserviceTool(cfg),
		tools_products.CreateProducts_listbyserviceTool(cfg),
		tools_reports.CreateReports_listbyserviceTool(cfg),
		tools_authorizationservers.CreateAuthorizationservers_getTool(cfg),
		tools_authorizationservers.CreateAuthorizationservers_updateTool(cfg),
		tools_authorizationservers.CreateAuthorizationservers_createorupdateTool(cfg),
		tools_authorizationservers.CreateAuthorizationservers_deleteTool(cfg),
		tools_subscriptions.CreateSubscriptions_listbyserviceTool(cfg),
		tools_tenantaccess.CreateTenantaccess_regeneratesecondarykeyTool(cfg),
		tools_backends.CreateBackends_deleteTool(cfg),
		tools_backends.CreateBackends_getTool(cfg),
		tools_backends.CreateBackends_updateTool(cfg),
		tools_backends.CreateBackends_createorupdateTool(cfg),
		tools_tenantconfiguration.CreateTenantconfiguration_deployTool(cfg),
		tools_tenantaccess.CreateTenantaccess_getTool(cfg),
		tools_tenantaccess.CreateTenantaccess_updateTool(cfg),
		tools_productsubscriptions.CreateProductsubscriptions_listbyproductTool(cfg),
		tools_subscriptions.CreateSubscriptions_regeneratesecondarykeyTool(cfg),
		tools_apioperations.CreateApioperations_deleteTool(cfg),
		tools_apioperations.CreateApioperations_getTool(cfg),
		tools_apioperations.CreateApioperations_updateTool(cfg),
		tools_apioperations.CreateApioperations_createorupdateTool(cfg),
		tools_tenantconfiguration.CreateTenantconfiguration_saveTool(cfg),
		tools_authorizationservers.CreateAuthorizationservers_listbyserviceTool(cfg),
		tools_certificates.CreateCertificates_createorupdateTool(cfg),
		tools_certificates.CreateCertificates_deleteTool(cfg),
		tools_certificates.CreateCertificates_getTool(cfg),
		tools_loggers.CreateLoggers_listbyserviceTool(cfg),
		tools_apis.CreateApis_listbyserviceTool(cfg),
		tools_usersubscriptions.CreateUsersubscriptions_listbyuserTool(cfg),
		tools_identityprovider.CreateIdentityproviders_listbyserviceTool(cfg),
		tools_tenantconfigurationsyncstate.CreateTenantconfigurationsyncstate_getTool(cfg),
		tools_groups.CreateGroups_deleteTool(cfg),
		tools_groups.CreateGroups_getTool(cfg),
		tools_groups.CreateGroups_updateTool(cfg),
		tools_groups.CreateGroups_createorupdateTool(cfg),
		tools_productapis.CreateProductapis_removeTool(cfg),
		tools_productapis.CreateProductapis_addTool(cfg),
		tools_usergroups.CreateUsergroups_listbyuserTool(cfg),
		tools_groupusers.CreateGroupusers_listbygroupTool(cfg),
		tools_productapis.CreateProductapis_listbyproductTool(cfg),
		tools_policysnippets.CreatePolicysnippets_listbyserviceTool(cfg),
		tools_backends.CreateBackends_listbyserviceTool(cfg),
		tools_loggers.CreateLoggers_deleteTool(cfg),
		tools_loggers.CreateLoggers_getTool(cfg),
		tools_loggers.CreateLoggers_updateTool(cfg),
		tools_loggers.CreateLoggers_createorupdateTool(cfg),
		tools_groups.CreateGroups_listbyserviceTool(cfg),
		tools_property.CreateProperty_deleteTool(cfg),
		tools_property.CreateProperty_getTool(cfg),
		tools_property.CreateProperty_updateTool(cfg),
		tools_property.CreateProperty_createorupdateTool(cfg),
		tools_tenantaccess.CreateTenantaccess_regenerateprimarykeyTool(cfg),
		tools_subscriptions.CreateSubscriptions_getTool(cfg),
		tools_subscriptions.CreateSubscriptions_updateTool(cfg),
		tools_subscriptions.CreateSubscriptions_createorupdateTool(cfg),
		tools_subscriptions.CreateSubscriptions_deleteTool(cfg),
		tools_users.CreateUsers_generatessourlTool(cfg),
		tools_apis.CreateApis_deleteTool(cfg),
		tools_apis.CreateApis_getTool(cfg),
		tools_apis.CreateApis_updateTool(cfg),
		tools_apis.CreateApis_createorupdateTool(cfg),
		tools_tenantconfiguration.CreateTenantconfiguration_validateTool(cfg),
		tools_openidconnectproviders.CreateOpenidconnectproviders_listbyserviceTool(cfg),
	}
}
