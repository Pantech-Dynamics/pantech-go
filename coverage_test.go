package pantech

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// operationMethods maps every operationId in the public spec to the SDK method
// that calls it. TestSpecCoverage fails when the spec has an operation that is
// missing here, so a new endpoint cannot ship without a method. Method
// expressions make a renamed or deleted method a compile error.
var operationMethods = map[string]any{
	"listFunctions":                           (*FunctionsService).List,
	"createFunction":                          (*FunctionsService).Create,
	"getFunction":                             (*FunctionsService).Get,
	"updateFunction":                          (*FunctionsService).Update,
	"deleteFunction":                          (*FunctionsService).Delete,
	"deployFunction":                          (*FunctionsService).Deploy,
	"listFunctionKeys":                        (*FunctionsService).ListKeys,
	"createFunctionKey":                       (*FunctionsService).CreateKey,
	"revokeFunctionKey":                       (*FunctionsService).RevokeKey,
	"listFunctionInvocations":                 (*FunctionsService).ListInvocations,
	"invokeFunction":                          (*FunctionsService).Invoke,
	"invokeFunctionAsync":                     (*FunctionsService).InvokeAsync,
	"listFunctionAsyncInvocations":            (*FunctionsService).ListAsyncInvocations,
	"getFunctionAsyncInvocation":              (*FunctionsService).GetAsyncInvocation,
	"getFunctionInvocation":                   (*FunctionsService).GetInvocation,
	"getFunctionMetrics":                      (*FunctionsService).GetMetrics,
	"listFunctionSchedules":                   (*FunctionsService).ListSchedules,
	"createFunctionSchedule":                  (*FunctionsService).CreateSchedule,
	"updateFunctionSchedule":                  (*FunctionsService).UpdateSchedule,
	"deleteFunctionSchedule":                  (*FunctionsService).DeleteSchedule,
	"listFunctionVersions":                    (*FunctionsService).ListVersions,
	"listFunctionSecrets":                     (*FunctionsService).ListSecrets,
	"setFunctionSecrets":                      (*FunctionsService).SetSecrets,
	"deleteFunctionSecret":                    (*FunctionsService).DeleteSecret,
	"activateFunctionVersion":                 (*FunctionsService).ActivateVersion,
	"getMe":                                   (*MeService).Get,
	"revokeMe":                                (*MeService).Revoke,
	"getCredit":                               (*BillingService).GetCredit,
	"getFocusExport":                          (*BillingService).GetFocusExport,
	"createCreditPurchase":                    (*BillingService).CreateCreditPurchase,
	"getCreditPurchase":                       (*BillingService).GetCreditPurchase,
	"listReceipts":                            (*BillingService).ListReceipts,
	"getReceipt":                              (*BillingService).GetReceipt,
	"getReceiptPdf":                           (*BillingService).GetReceiptPDF,
	"getUsage":                                (*BillingService).GetUsage,
	"getUsageByResource":                      (*BillingService).GetUsageByResource,
	"listRegions":                             (*CatalogService).ListRegions,
	"listPlans":                               (*CatalogService).ListPlans,
	"listImages":                              (*ImagesService).List,
	"getImage":                                (*ImagesService).Get,
	"createImage":                             (*ImagesService).Create,
	"updateImage":                             (*ImagesService).Update,
	"deleteImage":                             (*ImagesService).Delete,
	"listApps":                                (*AppsService).List,
	"getApp":                                  (*AppsService).Get,
	"getInstanceApp":                          (*InstancesService).GetApp,
	"revealInstanceAppCredentials":            (*InstancesService).RevealAppCredentials,
	"openInstanceAppAdmin":                    (*InstancesService).OpenAppAdmin,
	"addInstanceAppSubnetRules":               (*InstancesService).AddAppSubnetRules,
	"getRateCard":                             (*CatalogService).GetRateCard,
	"setLoadBalancerSecurity":                 (*LoadBalancersService).SetSecurity,
	"listLoadBalancerWafEvents":               (*LoadBalancersService).ListWAFEvents,
	"getIpPreset":                             (*LoadBalancersService).GetIPPreset,
	"listTunnels":                             (*TunnelsService).List,
	"createTunnel":                            (*TunnelsService).Create,
	"getTunnel":                               (*TunnelsService).Get,
	"updateTunnel":                            (*TunnelsService).Update,
	"deleteTunnel":                            (*TunnelsService).Delete,
	"listTunnelDomains":                       (*TunnelsService).ListDomains,
	"addTunnelDomain":                         (*TunnelsService).AddDomain,
	"updateTunnelDomain":                      (*TunnelsService).UpdateDomain,
	"removeTunnelDomain":                      (*TunnelsService).RemoveDomain,
	"verifyTunnelDomain":                      (*TunnelsService).VerifyDomain,
	"listTunnelCredentials":                   (*TunnelsService).ListCredentials,
	"createTunnelCredential":                  (*TunnelsService).CreateCredential,
	"revokeTunnelCredential":                  (*TunnelsService).RevokeCredential,
	"getTunnelSummary":                        (*TunnelsService).Summary,
	"listAlertRules":                          (*AlertsService).ListRules,
	"getAlertRule":                            (*AlertsService).GetRule,
	"createAlertRule":                         (*AlertsService).CreateRule,
	"updateAlertRule":                         (*AlertsService).UpdateRule,
	"deleteAlertRule":                         (*AlertsService).DeleteRule,
	"testAlertRule":                           (*AlertsService).TestRule,
	"listAlerts":                              (*AlertsService).List,
	"acknowledgeAlert":                        (*AlertsService).Acknowledge,
	"listAuditLog":                            (*AuditLogService).List,
	"exportAuditLog":                          (*AuditLogService).Export,
	"listDiskOfferings":                       (*CatalogService).ListDiskOfferingsWithParams,
	"quoteDiskOffering":                       (*CatalogService).QuoteDiskOffering,
	"listDatabaseEngines":                     (*CatalogService).ListDatabaseEngines,
	"listKubernetesVersions":                  (*CatalogService).ListKubernetesVersions,
	"estimatePricing":                         (*CatalogService).EstimatePrice,
	"listInstances":                           (*InstancesService).List,
	"createInstance":                          (*InstancesService).Create,
	"getInstance":                             (*InstancesService).Get,
	"getInstanceAccess":                       (*InstancesService).GetAccess,
	"getInstanceSizing":                       (*InstancesService).GetSizing,
	"getInstanceActivity":                     (*InstancesService).GetActivity,
	"deleteInstance":                          (*InstancesService).Delete,
	"startInstance":                           (*InstancesService).Start,
	"stopInstance":                            (*InstancesService).Stop,
	"rebootInstance":                          (*InstancesService).Reboot,
	"rebuildInstance":                         (*InstancesService).Rebuild,
	"renameInstance":                          (*InstancesService).Rename,
	"resizeInstance":                          (*InstancesService).Resize,
	"changeInstanceSSHKey":                    (*InstancesService).ChangeSSHKey,
	"restoreInstance":                         (*InstancesService).Restore,
	"changeInstanceSecurityGroup":             (*InstancesService).ChangeSecurityGroup,
	"attachInstancePrivateNetwork":            (*InstancesService).AttachPrivateNetwork,
	"detachInstancePrivateNetwork":            (*InstancesService).DetachPrivateNetwork,
	"openInstanceConsole":                     (*InstancesService).OpenConsole,
	"issueVolumeKeyCredential":                (*InstancesService).IssueVolumeKeyCredential,
	"getInstanceMetrics":                      (*InstancesService).GetMetrics,
	"getInstanceUsage":                        (*InstancesService).GetUsage,
	"listInstanceVolumes":                     (*InstancesService).ListVolumes,
	"listInstanceSnapshots":                   (*InstancesService).ListSnapshots,
	"createInstanceSnapshot":                  (*InstancesService).CreateSnapshot,
	"getInstanceSnapshotSchedule":             (*InstancesService).GetSnapshotSchedule,
	"putInstanceSnapshotSchedule":             (*InstancesService).PutSnapshotSchedule,
	"openSSHAccess":                           (*InstancesService).OpenSSHAccess,
	"getSSHAccess":                            (*InstancesService).GetSSHAccess,
	"revokeSSHAccess":                         (*InstancesService).RevokeSSHAccess,
	"getInstanceAddressRotation":              (*InstancesService).GetDynamicIP,
	"putInstanceAddressRotation":              (*InstancesService).SetDynamicIP,
	"deleteInstanceAddressRotation":           (*InstancesService).DisableDynamicIP,
	"rotateInstanceAddressNow":                (*InstancesService).RotateDynamicIP,
	"listInstanceOrders":                      (*InstancesService).ListOrders,
	"getInstanceOrder":                        (*InstancesService).GetOrder,
	"listNetworks":                            (*NetworksService).List,
	"createNetwork":                           (*NetworksService).Create,
	"quoteNetwork":                            (*NetworksService).Quote,
	"getNetwork":                              (*NetworksService).Get,
	"deleteNetwork":                           (*NetworksService).Delete,
	"listSubnets":                             (*SubnetsService).List,
	"createSubnet":                            (*SubnetsService).Create,
	"getSubnet":                               (*SubnetsService).Get,
	"deleteSubnet":                            (*SubnetsService).Delete,
	"listFirewallRules":                       (*FirewallRulesService).List,
	"createFirewallRule":                      (*FirewallRulesService).Create,
	"getFirewallRule":                         (*FirewallRulesService).Get,
	"deleteFirewallRule":                      (*FirewallRulesService).Delete,
	"listPublicIPs":                           (*PublicIPsService).List,
	"createPublicIP":                          (*PublicIPsService).Create,
	"quotePublicIP":                           (*PublicIPsService).Quote,
	"getPublicIP":                             (*PublicIPsService).Get,
	"deletePublicIP":                          (*PublicIPsService).Delete,
	"attachPublicIP":                          (*PublicIPsService).Attach,
	"detachPublicIP":                          (*PublicIPsService).Detach,
	"listPortForwardingRules":                 (*PortForwardingRulesService).List,
	"createPortForwardingRule":                (*PortForwardingRulesService).Create,
	"getPortForwardingRule":                   (*PortForwardingRulesService).Get,
	"deletePortForwardingRule":                (*PortForwardingRulesService).Delete,
	"listSecurityGroups":                      (*SecurityGroupsService).List,
	"createSecurityGroup":                     (*SecurityGroupsService).Create,
	"getSecurityGroup":                        (*SecurityGroupsService).Get,
	"deleteSecurityGroup":                     (*SecurityGroupsService).Delete,
	"replaceSecurityGroupRules":               (*SecurityGroupsService).ReplaceRules,
	"listLoadBalancers":                       (*LoadBalancersService).List,
	"createLoadBalancer":                      (*LoadBalancersService).Create,
	"getLoadBalancer":                         (*LoadBalancersService).Get,
	"updateLoadBalancer":                      (*LoadBalancersService).Update,
	"deleteLoadBalancer":                      (*LoadBalancersService).Delete,
	"listVolumes":                             (*VolumesService).List,
	"createVolume":                            (*VolumesService).Create,
	"getVolume":                               (*VolumesService).Get,
	"deleteVolume":                            (*VolumesService).Delete,
	"attachVolume":                            (*VolumesService).Attach,
	"detachVolume":                            (*VolumesService).Detach,
	"resizeVolume":                            (*VolumesService).Resize,
	"getVolumeSnapshotSchedule":               (*VolumesService).GetSnapshotSchedule,
	"putVolumeSnapshotSchedule":               (*VolumesService).PutSnapshotSchedule,
	"listVolumeSnapshots":                     (*VolumesService).ListSnapshots,
	"createVolumeSnapshot":                    (*VolumesService).CreateSnapshot,
	"getVolumeUsage":                          (*VolumesService).GetUsage,
	"listSnapshots":                           (*SnapshotsService).List,
	"quoteSnapshot":                           (*SnapshotsService).Quote,
	"getSnapshot":                             (*SnapshotsService).Get,
	"deleteSnapshot":                          (*SnapshotsService).Delete,
	"restoreSnapshot":                         (*SnapshotsService).Restore,
	"getSnapshotUsage":                        (*SnapshotsService).GetUsage,
	"listDatabases":                           (*DatabasesService).List,
	"createDatabase":                          (*DatabasesService).Create,
	"getDatabase":                             (*DatabasesService).Get,
	"deleteDatabase":                          (*DatabasesService).Delete,
	"replaceDatabaseAccessRules":              (*DatabasesService).ReplaceAccessRules,
	"setDatabaseSecurityGroups":               (*DatabasesService).SetSecurityGroups,
	"changeDatabasePassword":                  (*DatabasesService).ChangePassword,
	"resetDatabasePassword":                   (*DatabasesService).ResetPassword,
	"startDatabase":                           (*DatabasesService).Start,
	"stopDatabase":                            (*DatabasesService).Stop,
	"resizeDatabaseStorage":                   (*DatabasesService).ResizeStorage,
	"getDatabaseSnapshotSchedule":             (*DatabasesService).GetSnapshotSchedule,
	"putDatabaseSnapshotSchedule":             (*DatabasesService).PutSnapshotSchedule,
	"listDatabaseSnapshots":                   (*DatabasesService).ListSnapshots,
	"createDatabaseSnapshot":                  (*DatabasesService).CreateSnapshot,
	"getDatabaseSnapshot":                     (*DatabasesService).GetSnapshot,
	"deleteDatabaseSnapshot":                  (*DatabasesService).DeleteSnapshot,
	"listDatabaseOrders":                      (*DatabasesService).ListOrders,
	"getDatabaseOrder":                        (*DatabasesService).GetOrder,
	"updateDatabase":                          (*DatabasesService).Update,
	"rebootDatabase":                          (*DatabasesService).Reboot,
	"resizeDatabase":                          (*DatabasesService).Resize,
	"getDatabaseMetrics":                      (*DatabasesService).Metrics,
	"listDatabaseMaintenance":                 (*DatabasesService).ListMaintenance,
	"applyDatabaseMaintenance":                (*DatabasesService).ApplyMaintenance,
	"getDatabaseLogs":                         (*DatabasesService).Logs,
	"listDatabaseAlerts":                      (*DatabasesService).ListAlerts,
	"upsertDatabaseAlert":                     (*DatabasesService).PutAlert,
	"deleteDatabaseAlert":                     (*DatabasesService).DeleteAlert,
	"createDatabaseUser":                      (*DatabasesService).CreateUser,
	"deleteDatabaseUser":                      (*DatabasesService).DeleteUser,
	"createLogicalDatabase":                   (*DatabasesService).CreateLogicalDatabase,
	"deleteLogicalDatabase":                   (*DatabasesService).DeleteLogicalDatabase,
	"listDatabaseReplicas":                    (*DatabasesService).ListReplicas,
	"createDatabaseReplica":                   (*DatabasesService).CreateReplica,
	"promoteDatabaseReplica":                  (*DatabasesService).Promote,
	"failoverDatabase":                        (*DatabasesService).Failover,
	"configureDatabasePooling":                (*DatabasesService).SetPooling,
	"listDatabaseEncryptionKeys":              (*DatabasesService).ListEncryptionKeys,
	"createDatabaseEncryptionKey":             (*DatabasesService).CreateEncryptionKey,
	"deleteDatabaseEncryptionKey":             (*DatabasesService).DeleteEncryptionKey,
	"enableDatabaseEncryptionKey":             (*DatabasesService).EnableEncryptionKey,
	"disableDatabaseEncryptionKey":            (*DatabasesService).DisableEncryptionKey,
	"listDatabasePrivateEndpoints":            (*DatabasesService).ListPrivateEndpoints,
	"createDatabasePrivateEndpoint":           (*DatabasesService).CreatePrivateEndpoint,
	"deleteDatabasePrivateEndpoint":           (*DatabasesService).DeletePrivateEndpoint,
	"listDatabaseParameterGroups":             (*DatabasesService).ListParameterGroups,
	"createDatabaseParameterGroup":            (*DatabasesService).CreateParameterGroup,
	"updateDatabaseParameterGroup":            (*DatabasesService).UpdateParameterGroup,
	"deleteDatabaseParameterGroup":            (*DatabasesService).DeleteParameterGroup,
	"updateDatabaseExtensions":                (*DatabasesService).SetExtensions,
	"getDatabaseInsights":                     (*DatabasesService).Insights,
	"getDatabaseRecommendations":              (*DatabasesService).Recommendations,
	"upgradeDatabaseMajorVersion":             (*DatabasesService).Upgrade,
	"listDatabaseBlueGreen":                   (*DatabasesService).ListBlueGreen,
	"createDatabaseBlueGreen":                 (*DatabasesService).CreateBlueGreen,
	"switchoverDatabaseBlueGreen":             (*DatabasesService).SwitchoverBlueGreen,
	"cancelDatabaseBlueGreen":                 (*DatabasesService).CancelBlueGreen,
	"mintDatabaseIAMToken":                    (*DatabasesService).CreateTemporaryLogin,
	"exportDatabase":                          (*DatabasesService).Export,
	"listDatabaseExports":                     (*DatabasesService).ListExports,
	"listKubernetesClusters":                  (*KubernetesService).ListClusters,
	"createKubernetesCluster":                 (*KubernetesService).CreateCluster,
	"getKubernetesCluster":                    (*KubernetesService).GetCluster,
	"scaleKubernetesCluster":                  (*KubernetesService).UpdateCluster,
	"deleteKubernetesCluster":                 (*KubernetesService).DeleteCluster,
	"upgradeKubernetesCluster":                (*KubernetesService).UpgradeCluster,
	"resizeKubernetesClusterPlan":             (*KubernetesService).ResizePlan,
	"upgradeKubernetesClusterNetwork":         (*KubernetesService).UpgradeNetwork,
	"startKubernetesCluster":                  (*KubernetesService).StartCluster,
	"stopKubernetesCluster":                   (*KubernetesService).StopCluster,
	"getKubernetesKubeconfig":                 (*KubernetesService).GetKubeconfig,
	"listKubernetesClusterNodes":              (*KubernetesService).ListNodes,
	"getKubernetesWorkloads":                  (*KubernetesService).GetWorkloads,
	"applyKubernetesManifest":                 (*KubernetesService).ApplyManifest,
	"getKubernetesLiveManifests":              (*KubernetesService).GetLiveManifests,
	"exposeKubernetesService":                 (*KubernetesService).ExposeService,
	"syncKubernetesRouting":                   (*KubernetesService).SyncRouting,
	"listKubernetesNodePools":                 (*KubernetesService).ListNodePools,
	"createKubernetesNodePool":                (*KubernetesService).CreateNodePool,
	"scaleKubernetesNodePool":                 (*KubernetesService).ScaleNodePool,
	"deleteKubernetesNodePool":                (*KubernetesService).DeleteNodePool,
	"listKubernetesAddons":                    (*KubernetesService).ListAddons,
	"toggleKubernetesAddon":                   (*KubernetesService).ToggleAddon,
	"configureKubernetesEndpointAccess":       (*KubernetesService).ConfigureEndpointAccess,
	"getKubernetesClusterCosts":               (*KubernetesService).GetCosts,
	"getKubernetesClusterCostRecommendations": (*KubernetesService).GetCostRecommendations,
	"getKubernetesClusterCostInsights":        (*KubernetesService).GetCostInsights,
	"setKubernetesClusterCostInsights":        (*KubernetesService).SetCostInsights,
	"listSSHKeys":                             (*SSHKeysService).List,
	"createSSHKey":                            (*SSHKeysService).Create,
	"getSSHKey":                               (*SSHKeysService).Get,
	"deleteSSHKey":                            (*SSHKeysService).Delete,
	"listWebhookEventTypes":                   (*WebhooksService).ListEventTypes,
	"listWebhooks":                            (*WebhooksService).List,
	"createWebhook":                           (*WebhooksService).Create,
	"getWebhook":                              (*WebhooksService).Get,
	"updateWebhook":                           (*WebhooksService).Update,
	"deleteWebhook":                           (*WebhooksService).Delete,
	"testWebhook":                             (*WebhooksService).Test,
	"rotateWebhookSecret":                     (*WebhooksService).RotateSecret,
	"listWebhookDeliveries":                   (*WebhooksService).ListDeliveries,
	"getWebhookDelivery":                      (*WebhooksService).GetDelivery,
	"redeliverWebhook":                        (*WebhooksService).Redeliver,
	"listCloudConnections":                    (*MigrateService).ListConnections,
	"createCloudConnection":                   (*MigrateService).CreateConnection,
	"getCloudConnection":                      (*MigrateService).GetConnection,
	"updateCloudConnection":                   (*MigrateService).UpdateConnection,
	"deleteCloudConnection":                   (*MigrateService).DeleteConnection,
	"listCloudScans":                          (*MigrateService).ListScans,
	"startCloudScan":                          (*MigrateService).StartScan,
	"getCloudScan":                            (*MigrateService).GetScan,
	"listMigrations":                          (*MigrateService).ListMigrations,
	"createMigration":                         (*MigrateService).CreateMigration,
	"getMigration":                            (*MigrateService).GetMigration,
	"renameMigration":                         (*MigrateService).RenameMigration,
	"deleteMigration":                         (*MigrateService).DeleteMigration,
	"updateMigrationItem":                     (*MigrateService).UpdateItem,
	"exportMigrationTerraform":                (*MigrateService).ExportTerraform,
	"createMigrationProposal":                 (*MigrateService).CreateProposal,
	"listMigrationProposals":                  (*MigrateService).ListProposals,
	"getMigrationProposal":                    (*MigrateService).GetProposal,
	"applyMigrationProposal":                  (*MigrateService).ApplyProposal,
	"listCloudProviders":                      (*MigrateService).ListProviders,
	"createCloudAgentEnrollment":              (*MigrateService).CreateAgentEnrollment,
	"revokeCloudAgent":                        (*MigrateService).RevokeAgent,
	"sendMigrationInvites":                    (*MigrateService).SendInvites,
	"getCopyAccess":                           (*MigrateService).GetCopyAccess,
	"putCopyAccess":                           (*MigrateService).SetCopyAccess,
	"listBucketImports":                       (*MigrateService).ListBucketImports,
	"startBucketImport":                       (*MigrateService).StartBucketImport,
	"getBucketImport":                         (*MigrateService).GetBucketImport,
	"cancelBucketImport":                      (*MigrateService).CancelBucketImport,
	"resyncBucketImport":                      (*MigrateService).ResyncBucketImport,
	"startServerCopy":                         (*MigrateService).StartServerCopy,
	"getServerCopyTemplate":                   (*MigrateService).GetServerCopyTemplate,
	"listServerCopies":                        (*MigrateService).ListServerCopies,
	"getServerCopy":                           (*MigrateService).GetServerCopy,
	"syncServerCopy":                          (*MigrateService).SyncServerCopy,
	"cutOverServerCopy":                       (*MigrateService).CutOverServerCopy,
	"cancelServerCopy":                        (*MigrateService).CancelServerCopy,
	"startDatabaseImport":                     (*MigrateService).StartDatabaseImport,
	"listDatabaseImports":                     (*MigrateService).ListDatabaseImports,
	"getDatabaseImport":                       (*MigrateService).GetDatabaseImport,
	"checkDatabaseImportReadiness":            (*MigrateService).CheckDatabaseImportReadiness,
	"cutOverDatabaseImport":                   (*MigrateService).CutOverDatabaseImport,
	"cancelDatabaseImport":                    (*MigrateService).CancelDatabaseImport,
	"revokeDatabaseImportAccess":              (*MigrateService).RevokeDatabaseImportAccess,
	"startKubernetesMove":                     (*MigrateService).StartKubernetesMove,
	"listKubernetesMoves":                     (*MigrateService).ListKubernetesMoves,
	"getKubernetesMoveSourceAccess":           (*MigrateService).GetKubernetesMoveSourceAccess,
	"getKubernetesMove":                       (*MigrateService).GetKubernetesMove,
	"previewKubernetesMove":                   (*MigrateService).PreviewKubernetesMove,
	"applyKubernetesMove":                     (*MigrateService).ApplyKubernetesMove,
	"syncKubernetesMoveVolumes":               (*MigrateService).SyncKubernetesMoveVolumes,
	"cutoverKubernetesMove":                   (*MigrateService).CutOverKubernetesMove,
	"cancelKubernetesMove":                    (*MigrateService).CancelKubernetesMove,
	"downloadKubernetesMoveManifests":         (*MigrateService).DownloadKubernetesMoveManifests,
	"listDNSZones":                            (*DNSService).ListZones,
	"createDNSZone":                           (*DNSService).CreateZone,
	"getDNSZone":                              (*DNSService).GetZone,
	"updateDNSZone":                           (*DNSService).UpdateZone,
	"deleteDNSZone":                           (*DNSService).DeleteZone,
	"verifyDNSZone":                           (*DNSService).VerifyZone,
	"listDNSRecords":                          (*DNSService).ListRecords,
	"createDNSRecord":                         (*DNSService).CreateRecord,
	"getDNSRecord":                            (*DNSService).GetRecord,
	"updateDNSRecord":                         (*DNSService).UpdateRecord,
	"deleteDNSRecord":                         (*DNSService).DeleteRecord,
	"batchDNSRecords":                         (*DNSService).BatchRecords,
	"exportDNSZone":                           (*DNSService).ExportZone,
	"importDNSZone":                           (*DNSService).ImportZone,
	"listDomainTLDs":                          (*DomainsService).ListTLDs,
	"searchDomains":                           (*DomainsService).Search,
	"checkDomainTransfer":                     (*DomainsService).CheckTransfer,
	"listDomains":                             (*DomainsService).List,
	"registerDomain":                          (*DomainsService).Register,
	"transferDomain":                          (*DomainsService).Transfer,
	"getDomain":                               (*DomainsService).Get,
	"updateDomain":                            (*DomainsService).Update,
	"setDomainNameServers":                    (*DomainsService).SetNameServers,
	"getDomainContact":                        (*DomainsService).GetContact,
	"updateDomainContact":                     (*DomainsService).UpdateContact,
	"renewDomain":                             (*DomainsService).Renew,
	"enableDomainPrivacy":                     (*DomainsService).EnablePrivacy,
	"requestDomainAuthCode":                   (*DomainsService).RequestAuthCode,
	"getDomainAuthCode":                       (*DomainsService).GetAuthCode,
	"listDomainOrders":                        (*DomainsService).ListOrders,
	"getDomainOrder":                          (*DomainsService).GetOrder,
	"retryDomainOrderPayment":                 (*DomainsService).RetryOrderPayment,
	"getRegistryNamespace":                    (*RegistryService).GetNamespace,
	"setRegistryNamespace":                    (*RegistryService).SetNamespace,
	"listRegistryRepositories":                (*RegistryService).ListRepositories,
	"createRegistryRepository":                (*RegistryService).CreateRepository,
	"getRegistryRepository":                   (*RegistryService).GetRepository,
	"updateRegistryRepository":                (*RegistryService).UpdateRepository,
	"deleteRegistryRepository":                (*RegistryService).DeleteRepository,
	"listRegistryTags":                        (*RegistryService).ListTags,
	"getRegistryTag":                          (*RegistryService).GetTag,
	"deleteRegistryTag":                       (*RegistryService).DeleteTag,
	"listRegistryTokens":                      (*RegistryService).ListTokens,
	"createRegistryToken":                     (*RegistryService).CreateToken,
	"deleteRegistryToken":                     (*RegistryService).DeleteToken,
	"listIamActions":                          (*IAMService).ListActions,
	"getIamSettings":                          (*IAMService).GetSettings,
	"updateIamSettings":                       (*IAMService).UpdateSettings,
	"listIamTeams":                            (*IAMService).ListTeams,
	"createIamTeam":                           (*IAMService).CreateTeam,
	"getIamTeam":                              (*IAMService).GetTeam,
	"updateIamTeam":                           (*IAMService).UpdateTeam,
	"deleteIamTeam":                           (*IAMService).DeleteTeam,
	"listIamTeamMembers":                      (*IAMService).ListTeamMembers,
	"addIamTeamMember":                        (*IAMService).AddTeamMember,
	"removeIamTeamMember":                     (*IAMService).RemoveTeamMember,
	"listIamPolicies":                         (*IAMService).ListPolicies,
	"createIamPolicy":                         (*IAMService).CreatePolicy,
	"getIamPolicy":                            (*IAMService).GetPolicy,
	"updateIamPolicy":                         (*IAMService).UpdatePolicy,
	"deleteIamPolicy":                         (*IAMService).DeletePolicy,
	"listIamPolicyAttachments":                (*IAMService).ListAttachments,
	"attachIamPolicy":                         (*IAMService).Attach,
	"detachIamPolicy":                         (*IAMService).Detach,
	"getIamEffectiveAccess":                   (*IAMService).GetEffectiveAccess,
	"simulateIamAccess":                       (*IAMService).Simulate,
	"listIamMembers":                          (*IAMService).ListMembers,
	"listCertificates":                        (*CertificatesService).List,
	"requestCertificate":                      (*CertificatesService).Request,
	"importCertificate":                       (*CertificatesService).Import,
	"getCertificate":                          (*CertificatesService).Get,
	"updateCertificate":                       (*CertificatesService).Update,
	"verifyCertificate":                       (*CertificatesService).Verify,
	"reimportCertificate":                     (*CertificatesService).Reimport,
	"exportCertificate":                       (*CertificatesService).Export,
	"revokeCertificate":                       (*CertificatesService).Revoke,
	"deleteCertificate":                       (*CertificatesService).Delete,
	"quoteDNSZones":                           (*DNSService).QuoteZones,
	"getObjectStorage":                        (*ObjectStorageService).GetStatus,
	"getObjectStorageUsage":                   (*ObjectStorageService).GetUsage,
	"updateObjectStorageSettings":             (*ObjectStorageService).UpdateSettings,
	"listObjectStorageKeys":                   (*ObjectStorageService).ListKeys,
	"createObjectStorageKey":                  (*ObjectStorageService).CreateKey,
	"revokeObjectStorageKey":                  (*ObjectStorageService).RevokeKey,
	"listBuckets":                             (*BucketsService).List,
	"createBucket":                            (*BucketsService).Create,
	"getBucket":                               (*BucketsService).Get,
	"updateBucket":                            (*BucketsService).Update,
	"deleteBucket":                            (*BucketsService).Delete,
	"getBucketStats":                          (*BucketsService).GetStats,
	"emptyBucket":                             (*BucketsService).Empty,
	"listBucketObjects":                       (*BucketsService).ListObjects,
	"getBucketObjectMeta":                     (*BucketsService).GetObjectMeta,
	"downloadBucketObject":                    (*BucketsService).DownloadObject,
	"presignBucketObjectDownload":             (*BucketsService).PresignDownload,
	"uploadBucketObject":                      (*BucketsService).UploadObject,
	"presignBucketObjectUpload":               (*BucketsService).PresignUpload,
	"createBucketUploadForm":                  (*BucketsService).CreateUploadForm,
	"createBucketFolder":                      (*BucketsService).CreateFolder,
	"copyBucketObject":                        (*BucketsService).CopyObject,
	"deleteBucketObjects":                     (*BucketsService).DeleteObjects,
	"putBucketObjectTags":                     (*BucketsService).PutObjectTags,
	"putObjectLock":                           (*BucketsService).PutObjectLock,
	"putBucketObjectVisibility":               (*BucketsService).PutObjectVisibility,
	"restoreBucketObjectVersion":              (*BucketsService).RestoreObjectVersion,
	"listBucketMultipartUploads":              (*BucketsService).ListMultipartUploads,
	"startBucketMultipartUpload":              (*BucketsService).StartMultipartUpload,
	"signBucketMultipartPart":                 (*BucketsService).SignMultipartPart,
	"signBucketMultipartParts":                (*BucketsService).SignMultipartParts,
	"uploadBucketMultipartPart":               (*BucketsService).UploadMultipartPart,
	"completeBucketMultipartUpload":           (*BucketsService).CompleteMultipartUpload,
	"abortBucketMultipartUpload":              (*BucketsService).AbortMultipartUpload,
	"getBucketCORS":                           (*BucketsService).GetCORS,
	"putBucketCORS":                           (*BucketsService).PutCORS,
	"getBucketLifecycle":                      (*BucketsService).GetLifecycle,
	"putBucketLifecycle":                      (*BucketsService).PutLifecycle,
	"getBucketTags":                           (*BucketsService).GetTags,
	"putBucketTags":                           (*BucketsService).PutTags,
	"getBucketObjectLock":                     (*BucketsService).GetObjectLock,
	"putBucketObjectLock":                     (*BucketsService).PutObjectLockConfig,
	"listSharedBuckets":                       (*BucketsService).ListShared,
	"listBucketShares":                        (*BucketsService).ListShares,
	"createBucketShare":                       (*BucketsService).CreateShare,
	"revokeBucketShare":                       (*BucketsService).RevokeShare,
	"listBucketNotifications":                 (*BucketsService).ListNotifications,
	"createBucketNotification":                (*BucketsService).CreateNotification,
	"updateBucketNotification":                (*BucketsService).UpdateNotification,
	"deleteBucketNotification":                (*BucketsService).DeleteNotification,
	"listBucketDomains":                       (*BucketsService).ListDomains,
	"createBucketDomain":                      (*BucketsService).CreateDomain,
	"updateBucketDomain":                      (*BucketsService).UpdateDomain,
	"deleteBucketDomain":                      (*BucketsService).DeleteDomain,
	"getResourceMap":                          (*ResourceMapService).Get,
	"listGoals":                               (*GoalsService).List,
	"createGoal":                              (*GoalsService).Create,
	"draftGoal":                               (*GoalsService).Draft,
	"getGoal":                                 (*GoalsService).Get,
	"updateGoal":                              (*GoalsService).Update,
	"deleteGoal":                              (*GoalsService).Delete,
	"listGoalProposals":                       (*GoalsService).ListProposals,
	"approveGoalProposal":                     (*GoalsService).ApproveProposal,
	"rejectGoalProposal":                      (*GoalsService).RejectProposal,
	"getOperation":                            (*OperationsService).Get,
	"streamOperation":                         (*OperationsService).Stream,
}

// aheadOfSpec are operations the SDK already supports that the spec in
// testdata does not list yet, with the route from the API contract, so
// TestSpecRoutes checks them too. Remove an entry once the spec has it.
var aheadOfSpec = map[string]specOperation{}

// notInSDK are spec operations the SDK deliberately has no method for yet,
// each with the reason. Agent sessions answer only AI apps connected through
// Pantech's MCP server; a standard API key gets 403
// AGENT_SESSIONS_NOT_FOR_API_KEYS. Remove an entry when its method is added.
var notInSDK = map[string]string{
	// In the published spec, not yet wrapped by a method.
	"getDatabaseCACertificate": "not wrapped yet; call Client.Do",
	"resetInstancePassword":    "not wrapped yet; call Client.Do",
	"listInstancePublicIPs":    "not wrapped yet; call Client.Do",
	"addInstancePublicIPs":     "not wrapped yet; call Client.Do",
	"detachInstancePublicIPs":  "not wrapped yet; call Client.Do",
	"listEmailDomains":         "email: not wrapped yet; call Client.Do",
	"createEmailDomain":        "email: not wrapped yet; call Client.Do",
	"getEmailDomain":           "email: not wrapped yet; call Client.Do",
	"deleteEmailDomain":        "email: not wrapped yet; call Client.Do",
	"verifyEmailDomain":        "email: not wrapped yet; call Client.Do",
	"listEmailSendingKeys":     "email: not wrapped yet; call Client.Do",
	"createEmailSendingKey":    "email: not wrapped yet; call Client.Do",
	"revokeEmailSendingKey":    "email: not wrapped yet; call Client.Do",
	"sendEmail":                "email: not wrapped yet; call Client.Do",
	"listEmails":               "email: not wrapped yet; call Client.Do",
	"sendEmailBatch":           "email: not wrapped yet; call Client.Do",
	"getEmail":                 "email: not wrapped yet; call Client.Do",
	"rescheduleEmail":          "email: not wrapped yet; call Client.Do",
	"listEmailEvents":          "email: not wrapped yet; call Client.Do",
	"cancelEmail":              "email: not wrapped yet; call Client.Do",
	"getEmailSending":          "email: not wrapped yet; call Client.Do",
	"getEmailPacks":            "email: not wrapped yet; call Client.Do",
	"buyEmailPacks":            "email: not wrapped yet; call Client.Do",
	"listEmailPackOrders":      "email: not wrapped yet; call Client.Do",
	"getEmailPackOrder":        "email: not wrapped yet; call Client.Do",
	"listEmailSuppressions":    "email: not wrapped yet; call Client.Do",
	"addEmailSuppression":      "email: not wrapped yet; call Client.Do",
	"removeEmailSuppression":   "email: not wrapped yet; call Client.Do",
	"getInstanceAgent":         "agent sessions: MCP-connected AI apps only",
	"startAgentSession":        "agent sessions: MCP-connected AI apps only",
	"listAgentSessions":        "agent sessions: MCP-connected AI apps only",
	"getAgentSession":          "agent sessions: MCP-connected AI apps only",
	"messageAgentSession":      "agent sessions: MCP-connected AI apps only",
	"callAgentTool":            "agent sessions: MCP-connected AI apps only",
	"getAgentToolCall":         "agent sessions: MCP-connected AI apps only",
	"listAgentSessionEvents":   "agent sessions: MCP-connected AI apps only",
	"decideAgentApproval":      "agent sessions: MCP-connected AI apps only",
	"terminateAgentSession":    "agent sessions: MCP-connected AI apps only",
	"getAgentSessionReport":    "agent sessions: MCP-connected AI apps only",
	"setUpInstanceAgent":       "agent sessions: MCP-connected AI apps only",
}

// noIdempotencyKey are the writes the spec marks x-no-idempotency-key that the
// SDK sends without one, because they make nothing.
var noIdempotencyKey = map[string]bool{
	"draftGoal":                    true,
	"revealInstanceAppCredentials": true,
}

// specOperation is one operation read from the spec.
type specOperation struct {
	id, method, path string
}

var (
	specPathLine   = regexp.MustCompile(`^  "?(/[^":]*)"?:\s*$`)
	specMethodLine = regexp.MustCompile(`^    (get|put|post|patch|delete):\s*$`)
	specOpIDLine   = regexp.MustCompile(`^\s+operationId:\s*"?([A-Za-z0-9_]+)"?\s*$`)
)

// readSpecOperations is a deliberately tiny line-based reader for the spec's
// paths, methods and operationIds, so the SDK needs no YAML dependency. It
// relies on the spec's two-space indentation (paths at 2, methods at 4).
func readSpecOperations(t *testing.T, file string) []specOperation {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatalf("opening the spec: %v", err)
	}
	defer f.Close()
	var ops []specOperation
	var path, method string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if m := specPathLine.FindStringSubmatch(line); m != nil {
			path, method = strings.TrimPrefix(m[1], "/public/v1"), ""
			continue
		}
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") && strings.TrimSpace(line) != "" {
			path = "" // another key at path level, such as a components section
		}
		if m := specMethodLine.FindStringSubmatch(line); m != nil && path != "" {
			method = strings.ToUpper(m[1])
			continue
		}
		if m := specOpIDLine.FindStringSubmatch(line); m != nil && method != "" {
			ops = append(ops, specOperation{id: m[1], method: method, path: path})
			method = ""
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("reading the spec: %v", err)
	}
	if len(ops) == 0 {
		t.Fatalf("found no operations in %s", file)
	}
	return ops
}

func TestSpecCoverage(t *testing.T) {
	ops := readSpecOperations(t, "testdata/public-api.yaml")
	inSpec := map[string]bool{}
	for _, op := range ops {
		inSpec[op.id] = true
		if _, skip := notInSDK[op.id]; skip {
			if _, ok := operationMethods[op.id]; ok {
				t.Errorf("%s has a method and is listed in notInSDK: remove it from notInSDK", op.id)
			}
			continue
		}
		if _, ok := operationMethods[op.id]; !ok {
			t.Errorf("spec operation %s (%s %s) has no SDK method: add one and list it in operationMethods", op.id, op.method, op.path)
		}
	}
	for id := range aheadOfSpec {
		if inSpec[id] {
			t.Errorf("aheadOfSpec lists %s, which the spec now has: remove it", id)
		}
		if _, ok := operationMethods[id]; !ok {
			t.Errorf("aheadOfSpec lists %s, which has no method in operationMethods", id)
		}
	}
	for id := range notInSDK {
		if !inSpec[id] {
			t.Errorf("notInSDK lists %s, which is not in the spec: remove it", id)
		}
	}
	for id := range operationMethods {
		if _, ahead := aheadOfSpec[id]; !inSpec[id] && !ahead {
			t.Errorf("operationMethods lists %s, which is not in the spec: remove it or add it to aheadOfSpec", id)
		}
	}
	t.Logf("%d operations in the spec, %d mapped, %d not in the SDK", len(ops), len(operationMethods), len(notInSDK))
}

// TestSpecRoutes calls every mapped method against a recording server and
// checks it sends the spec's method and path.
func TestSpecRoutes(t *testing.T) {
	var mu sync.Mutex
	var got []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r)
		mu.Unlock()
		if strings.HasSuffix(r.URL.Path, "/events") {
			w.Header().Set("Content-Type", "text/event-stream")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := newTestClientAt(t, srv.URL)

	routes := map[string]specOperation{}
	for _, op := range readSpecOperations(t, "testdata/public-api.yaml") {
		// The first route with an id wins: the published spec gives
		// putBucketObjectLock to two routes, the object's lock and then the
		// bucket's default (putBucketObjectLockConfig here).
		if _, seen := routes[op.id]; !seen {
			routes[op.id] = op
		}
	}
	for id, op := range aheadOfSpec {
		if _, inSpec := routes[id]; !inSpec {
			op.id = id
			routes[id] = op
		}
	}

	for id, fn := range operationMethods {
		op, ok := routes[id]
		if !ok {
			continue
		}
		mu.Lock()
		got = nil
		mu.Unlock()
		callWithPlaceholders(t, c, fn)
		mu.Lock()
		reqs := got
		mu.Unlock()
		if len(reqs) != 1 {
			t.Errorf("%s: made %d requests, want 1", id, len(reqs))
			continue
		}
		r := reqs[0]
		// QuoteMeta escapes the braces of {param}, hence the escaped pattern.
		want := regexp.MustCompile("^/public/v1" + regexp.MustCompile(`\\\{[^}]+\\\}`).ReplaceAllString(regexp.QuoteMeta(op.path), `[^/]+`) + "$")
		if r.Method != op.method || !want.MatchString(r.URL.Path) {
			t.Errorf("%s: sent %s %s, want %s %s", id, r.Method, r.URL.Path, op.method, op.path)
		}
		switch key := r.Header.Get("Idempotency-Key"); {
		case noIdempotencyKey[id] && key != "":
			t.Errorf("%s: sent an Idempotency-Key, want none", id)
		case !noIdempotencyKey[id] && isWrite(r.Method) && key == "":
			t.Errorf("%s: write sent without an Idempotency-Key", id)
		}
	}
}

// callWithPlaceholders calls a method expression with its service from c and
// placeholder arguments, and drains an iterator if it returns one.
func callWithPlaceholders(t *testing.T, c *Client, fn any) {
	t.Helper()
	v := reflect.ValueOf(fn)
	ft := v.Type()
	recv := serviceFor(t, c, ft.In(0))
	args := []reflect.Value{recv, reflect.ValueOf(context.Background())}
	n := ft.NumIn()
	if ft.IsVariadic() {
		n-- // ...RequestOption: Call fills it in
	}
	for i := 2; i < n; i++ {
		switch in := ft.In(i); in.Kind() {
		case reflect.String:
			args = append(args, reflect.ValueOf("id_"+string(rune('a'+i))))
		case reflect.Int:
			args = append(args, reflect.ValueOf(1))
		default:
			args = append(args, reflect.Zero(in))
		}
	}
	out := v.Call(args)
	if len(out) == 1 && out[0].Kind() == reflect.Func { // iter.Seq2
		yield := reflect.MakeFunc(out[0].Type().In(0), func([]reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(false)}
		})
		out[0].Call([]reflect.Value{yield})
	}
}

func serviceFor(t *testing.T, c *Client, typ reflect.Type) reflect.Value {
	t.Helper()
	cv := reflect.ValueOf(c).Elem()
	for i := 0; i < cv.NumField(); i++ {
		if f := cv.Field(i); f.Type() == typ && f.CanInterface() {
			return f
		}
	}
	t.Fatalf("Client has no field of type %s", typ)
	return reflect.Value{}
}
