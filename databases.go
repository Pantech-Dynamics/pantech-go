package pantech

import (
	"context"
	"iter"
	"net/url"
)

// DatabasesService manages managed databases and their orders.
type DatabasesService struct{ c *Client }

// List lists databases: GET /databases.
// Scope: read.
func (s *DatabasesService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[Database], error) {
	var out Page[Database]
	if err := s.c.Do(ctx, "GET", "/databases", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// All iterates over every item of List, fetching pages as needed.
// It stops at the first error, which it yields.
func (s *DatabasesService) All(ctx context.Context, params *ListParams, opts ...RequestOption) iter.Seq2[Database, error] {
	var p ListParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[Database], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Create creates a database: POST /databases.
// Scope: write.
func (s *DatabasesService) Create(ctx context.Context, req CreateDatabaseRequest, opts ...RequestOption) (*DatabaseOrderAccepted, error) {
	var out DatabaseOrderAccepted
	if err := s.c.Do(ctx, "POST", "/databases", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get gets a database: GET /databases/{database_id}.
// Scope: read.
func (s *DatabasesService) Get(ctx context.Context, databaseID string, opts ...RequestOption) (*Database, error) {
	var out Database
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a database: DELETE /databases/{database_id}.
// Scope: write.
func (s *DatabasesService) Delete(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", "/databases/"+url.PathEscape(databaseID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReplaceAccessRules replaces access rules: PUT /databases/{database_id}/access-rules.
// Scope: write.
func (s *DatabasesService) ReplaceAccessRules(ctx context.Context, databaseID string, req ReplaceDatabaseAccessRulesRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PUT", "/databases/"+url.PathEscape(databaseID)+"/access-rules", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetSecurityGroups attaches security groups: PUT /databases/{database_id}/security-groups.
// Scope: write.
func (s *DatabasesService) SetSecurityGroups(ctx context.Context, databaseID string, req SetDatabaseSecurityGroupsRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PUT", "/databases/"+url.PathEscape(databaseID)+"/security-groups", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ChangePassword sets the password: PUT /databases/{database_id}/password.
// Scope: write.
func (s *DatabasesService) ChangePassword(ctx context.Context, databaseID string, req ChangeDatabasePasswordRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PUT", "/databases/"+url.PathEscape(databaseID)+"/password", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResetPassword resets the password: POST /databases/{database_id}/reset-password.
// Scope: write.
func (s *DatabasesService) ResetPassword(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabasePasswordAccepted, error) {
	var out DatabasePasswordAccepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/reset-password", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Start starts a database: POST /databases/{database_id}/start.
// Scope: write.
func (s *DatabasesService) Start(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/start", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Stop stops a database: POST /databases/{database_id}/stop.
// Scope: write.
func (s *DatabasesService) Stop(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/stop", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResizeStorage grows a database's storage: POST /databases/{database_id}/resize-storage.
// Scope: write.
func (s *DatabasesService) ResizeStorage(ctx context.Context, databaseID string, req ResizeDatabaseStorageRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/resize-storage", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSnapshotSchedule gets a database's snapshot schedule: GET /databases/{database_id}/snapshot-schedule.
// Scope: read.
func (s *DatabasesService) GetSnapshotSchedule(ctx context.Context, databaseID string, opts ...RequestOption) (*SnapshotSchedule, error) {
	var out SnapshotSchedule
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/snapshot-schedule", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutSnapshotSchedule sets a database's snapshot schedule: PUT /databases/{database_id}/snapshot-schedule.
// Scope: write.
func (s *DatabasesService) PutSnapshotSchedule(ctx context.Context, databaseID string, req PutSnapshotScheduleRequest, opts ...RequestOption) (*SnapshotSchedule, error) {
	var out SnapshotSchedule
	if err := s.c.Do(ctx, "PUT", "/databases/"+url.PathEscape(databaseID)+"/snapshot-schedule", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSnapshots lists a database's snapshots: GET /databases/{database_id}/snapshots.
// Scope: read.
func (s *DatabasesService) ListSnapshots(ctx context.Context, databaseID string, params *ListParams, opts ...RequestOption) (*Page[Snapshot], error) {
	var out Page[Snapshot]
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/snapshots", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AllSnapshots iterates over every item of ListSnapshots, fetching pages as needed.
// It stops at the first error, which it yields.
func (s *DatabasesService) AllSnapshots(ctx context.Context, databaseID string, params *ListParams, opts ...RequestOption) iter.Seq2[Snapshot, error] {
	var p ListParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[Snapshot], error) {
		p.Cursor = cursor
		return s.ListSnapshots(ctx, databaseID, &p, opts...)
	})
}

// CreateSnapshot snapshots a database: POST /databases/{database_id}/snapshots.
// Scope: write.
func (s *DatabasesService) CreateSnapshot(ctx context.Context, databaseID string, req CreateSnapshotRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/snapshots", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSnapshot gets a database's snapshot: GET /databases/{database_id}/snapshots/{snapshot_id}.
// Scope: read.
func (s *DatabasesService) GetSnapshot(ctx context.Context, databaseID string, snapshotID string, opts ...RequestOption) (*Snapshot, error) {
	var out Snapshot
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/snapshots/"+url.PathEscape(snapshotID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSnapshot deletes a database's snapshot: DELETE /databases/{database_id}/snapshots/{snapshot_id}.
// Scope: write.
func (s *DatabasesService) DeleteSnapshot(ctx context.Context, databaseID string, snapshotID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", "/databases/"+url.PathEscape(databaseID)+"/snapshots/"+url.PathEscape(snapshotID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListOrders lists database orders: GET /database-orders.
// Scope: read.
func (s *DatabasesService) ListOrders(ctx context.Context, params *PageParams, opts ...RequestOption) (*Page[DatabaseOrder], error) {
	var out Page[DatabaseOrder]
	if err := s.c.Do(ctx, "GET", "/database-orders", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AllOrders iterates over every item of ListOrders, fetching pages as needed.
// It stops at the first error, which it yields.
func (s *DatabasesService) AllOrders(ctx context.Context, params *PageParams, opts ...RequestOption) iter.Seq2[DatabaseOrder, error] {
	var p PageParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[DatabaseOrder], error) {
		p.Cursor = cursor
		return s.ListOrders(ctx, &p, opts...)
	})
}

// GetOrder gets a database order: GET /database-orders/{order_id}.
// Scope: read.
func (s *DatabasesService) GetOrder(ctx context.Context, orderID string, opts ...RequestOption) (*DatabaseOrder, error) {
	var out DatabaseOrder
	if err := s.c.Do(ctx, "GET", "/database-orders/"+url.PathEscape(orderID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a database's settings: PATCH /databases/{database_id}.
// Scope: write.
func (s *DatabasesService) Update(ctx context.Context, databaseID string, req UpdateDatabaseRequest, opts ...RequestOption) (*Database, error) {
	var out Database
	if err := s.c.Do(ctx, "PATCH", "/databases/"+url.PathEscape(databaseID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reboot restarts a database: POST /databases/{database_id}/reboot.
// Scope: write.
func (s *DatabasesService) Reboot(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/reboot", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resize moves a database to another plan: POST /databases/{database_id}/resize.
// Scope: write.
func (s *DatabasesService) Resize(ctx context.Context, databaseID string, req ResizeDatabaseRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/resize", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Metrics gets a database's metrics: GET /databases/{database_id}/metrics.
// Scope: read.
func (s *DatabasesService) Metrics(ctx context.Context, databaseID string, params *DatabaseMetricsParams, opts ...RequestOption) (*DatabaseMetrics, error) {
	var out DatabaseMetrics
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/metrics", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListMaintenance lists a database's maintenance events: GET /databases/{database_id}/maintenance.
// Scope: read.
func (s *DatabasesService) ListMaintenance(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseMaintenanceList, error) {
	var out DatabaseMaintenanceList
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/maintenance", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ApplyMaintenance applies a maintenance event now: POST /databases/{database_id}/maintenance/{event_id}/apply.
// Scope: write.
func (s *DatabasesService) ApplyMaintenance(ctx context.Context, databaseID string, eventID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/maintenance/"+url.PathEscape(eventID)+"/apply", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Logs reads a database's logs: GET /databases/{database_id}/logs.
// Scope: read.
func (s *DatabasesService) Logs(ctx context.Context, databaseID string, params *DatabaseLogsParams, opts ...RequestOption) (*DatabaseLogs, error) {
	var out DatabaseLogs
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/logs", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAlerts lists a database's alert rules: GET /databases/{database_id}/alerts.
// Scope: read.
func (s *DatabasesService) ListAlerts(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseAlertList, error) {
	var out DatabaseAlertList
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/alerts", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutAlert creates or changes the alert rule for a metric: POST /databases/{database_id}/alerts.
// Scope: write.
func (s *DatabasesService) PutAlert(ctx context.Context, databaseID string, req UpsertDatabaseAlertRequest, opts ...RequestOption) (*DatabaseAlertRuleSaved, error) {
	var out DatabaseAlertRuleSaved
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/alerts", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteAlert deletes an alert rule: DELETE /databases/{database_id}/alerts/{rule_id}.
// Scope: write.
func (s *DatabasesService) DeleteAlert(ctx context.Context, databaseID string, ruleID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", "/databases/"+url.PathEscape(databaseID)+"/alerts/"+url.PathEscape(ruleID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateUser creates a login in a database: POST /databases/{database_id}/users.
// Scope: write.
func (s *DatabasesService) CreateUser(ctx context.Context, databaseID string, req CreateDatabaseUserRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/users", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteUser deletes a login: DELETE /databases/{database_id}/users/{username}.
// Scope: write.
func (s *DatabasesService) DeleteUser(ctx context.Context, databaseID string, username string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", "/databases/"+url.PathEscape(databaseID)+"/users/"+url.PathEscape(username), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateLogicalDatabase creates a logical database inside a database: POST /databases/{database_id}/logical-databases.
// Scope: write.
func (s *DatabasesService) CreateLogicalDatabase(ctx context.Context, databaseID string, req CreateLogicalDatabaseRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/logical-databases", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteLogicalDatabase deletes a logical database: DELETE /databases/{database_id}/logical-databases/{db_name}.
// Scope: write.
func (s *DatabasesService) DeleteLogicalDatabase(ctx context.Context, databaseID string, name string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", "/databases/"+url.PathEscape(databaseID)+"/logical-databases/"+url.PathEscape(name), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListReplicas lists a database's read replicas: GET /databases/{database_id}/replicas.
// Scope: read.
func (s *DatabasesService) ListReplicas(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseReplicaList, error) {
	var out DatabaseReplicaList
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/replicas", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateReplica creates a read replica: POST /databases/{database_id}/replicas.
// Scope: write.
func (s *DatabasesService) CreateReplica(ctx context.Context, databaseID string, req CreateDatabaseReplicaRequest, opts ...RequestOption) (*DatabaseReplicaAccepted, error) {
	var out DatabaseReplicaAccepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/replicas", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Promote makes a read replica a standalone database: POST /databases/{database_id}/promote.
// Scope: write.
func (s *DatabasesService) Promote(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/promote", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Failover fails a database over to its standby: POST /databases/{database_id}/failover.
// Scope: write.
func (s *DatabasesService) Failover(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/failover", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetPooling turns the connection pooler on or off: PUT /databases/{database_id}/pooling.
// Scope: write.
func (s *DatabasesService) SetPooling(ctx context.Context, databaseID string, req ConfigureDatabasePoolingRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PUT", "/databases/"+url.PathEscape(databaseID)+"/pooling", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListEncryptionKeys lists your disk encryption keys: GET /database-encryption-keys.
// Scope: read.
func (s *DatabasesService) ListEncryptionKeys(ctx context.Context, opts ...RequestOption) (*DatabaseEncryptionKeyList, error) {
	var out DatabaseEncryptionKeyList
	if err := s.c.Do(ctx, "GET", "/database-encryption-keys", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateEncryptionKey creates a disk encryption key: POST /database-encryption-keys.
// Scope: write.
func (s *DatabasesService) CreateEncryptionKey(ctx context.Context, req CreateDatabaseEncryptionKeyRequest, opts ...RequestOption) (*DatabaseEncryptionKey, error) {
	var out DatabaseEncryptionKey
	if err := s.c.Do(ctx, "POST", "/database-encryption-keys", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteEncryptionKey deletes a disk encryption key: DELETE /database-encryption-keys/{encryption_key_id}.
// Scope: write.
func (s *DatabasesService) DeleteEncryptionKey(ctx context.Context, keyID string, opts ...RequestOption) (*DatabaseEncryptionKey, error) {
	var out DatabaseEncryptionKey
	if err := s.c.Do(ctx, "DELETE", "/database-encryption-keys/"+url.PathEscape(keyID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// EnableEncryptionKey enables a disk encryption key: POST /database-encryption-keys/{encryption_key_id}/enable.
// Scope: write.
func (s *DatabasesService) EnableEncryptionKey(ctx context.Context, keyID string, opts ...RequestOption) (*DatabaseEncryptionKey, error) {
	var out DatabaseEncryptionKey
	if err := s.c.Do(ctx, "POST", "/database-encryption-keys/"+url.PathEscape(keyID)+"/enable", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DisableEncryptionKey disables a disk encryption key: POST /database-encryption-keys/{encryption_key_id}/disable.
// Scope: write.
func (s *DatabasesService) DisableEncryptionKey(ctx context.Context, keyID string, opts ...RequestOption) (*DatabaseEncryptionKey, error) {
	var out DatabaseEncryptionKey
	if err := s.c.Do(ctx, "POST", "/database-encryption-keys/"+url.PathEscape(keyID)+"/disable", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListPrivateEndpoints lists a database's private endpoints: GET /databases/{database_id}/private-endpoints.
// Scope: read.
func (s *DatabasesService) ListPrivateEndpoints(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabasePrivateEndpointList, error) {
	var out DatabasePrivateEndpointList
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/private-endpoints", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreatePrivateEndpoint creates a private endpoint in one of your subnets: POST /databases/{database_id}/private-endpoints.
// Scope: write.
func (s *DatabasesService) CreatePrivateEndpoint(ctx context.Context, databaseID string, req CreateDatabasePrivateEndpointRequest, opts ...RequestOption) (*DatabasePrivateEndpoint, error) {
	var out DatabasePrivateEndpoint
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/private-endpoints", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeletePrivateEndpoint deletes a private endpoint: DELETE /databases/{database_id}/private-endpoints/{endpoint_id}.
// Scope: write.
func (s *DatabasesService) DeletePrivateEndpoint(ctx context.Context, databaseID string, endpointID string, opts ...RequestOption) (*DatabasePrivateEndpoint, error) {
	var out DatabasePrivateEndpoint
	if err := s.c.Do(ctx, "DELETE", "/databases/"+url.PathEscape(databaseID)+"/private-endpoints/"+url.PathEscape(endpointID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListParameterGroups lists your parameter groups: GET /database-parameter-groups.
// Scope: read.
func (s *DatabasesService) ListParameterGroups(ctx context.Context, opts ...RequestOption) (*DatabaseParameterGroupList, error) {
	var out DatabaseParameterGroupList
	if err := s.c.Do(ctx, "GET", "/database-parameter-groups", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateParameterGroup creates a parameter group: POST /database-parameter-groups.
// Scope: write.
func (s *DatabasesService) CreateParameterGroup(ctx context.Context, req CreateDatabaseParameterGroupRequest, opts ...RequestOption) (*DatabaseParameterGroup, error) {
	var out DatabaseParameterGroup
	if err := s.c.Do(ctx, "POST", "/database-parameter-groups", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateParameterGroup changes a parameter group: PATCH /database-parameter-groups/{group_id}.
// Scope: write.
func (s *DatabasesService) UpdateParameterGroup(ctx context.Context, groupID string, req UpdateDatabaseParameterGroupRequest, opts ...RequestOption) (*DatabaseParameterGroup, error) {
	var out DatabaseParameterGroup
	if err := s.c.Do(ctx, "PATCH", "/database-parameter-groups/"+url.PathEscape(groupID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteParameterGroup deletes a parameter group: DELETE /database-parameter-groups/{group_id}.
// Scope: write.
func (s *DatabasesService) DeleteParameterGroup(ctx context.Context, groupID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", "/database-parameter-groups/"+url.PathEscape(groupID), nil, nil, nil, opts...)
}

// SetExtensions sets the PostgreSQL extensions turned on: PUT /databases/{database_id}/extensions.
// Scope: write.
func (s *DatabasesService) SetExtensions(ctx context.Context, databaseID string, req UpdateDatabaseExtensionsRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PUT", "/databases/"+url.PathEscape(databaseID)+"/extensions", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Insights gets query insights: the statements that took the most time: GET /databases/{database_id}/insights.
// Scope: read.
func (s *DatabasesService) Insights(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseInsights, error) {
	var out DatabaseInsights
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/insights", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Recommendations gets recommendations for a database: GET /databases/{database_id}/recommendations.
// Scope: read.
func (s *DatabasesService) Recommendations(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseRecommendations, error) {
	var out DatabaseRecommendations
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/recommendations", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Upgrade upgrades a database's major engine version: POST /databases/{database_id}/upgrade.
// Scope: write.
func (s *DatabasesService) Upgrade(ctx context.Context, databaseID string, req UpgradeDatabaseRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/upgrade", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListBlueGreen lists a database's blue-green deployments: GET /databases/{database_id}/blue-green.
// Scope: read.
func (s *DatabasesService) ListBlueGreen(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseBlueGreenList, error) {
	var out DatabaseBlueGreenList
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/blue-green", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateBlueGreen builds a green copy of a database: POST /databases/{database_id}/blue-green.
// Scope: write.
func (s *DatabasesService) CreateBlueGreen(ctx context.Context, databaseID string, req CreateDatabaseBlueGreenRequest, opts ...RequestOption) (*DatabaseBlueGreenDeployment, error) {
	var out DatabaseBlueGreenDeployment
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/blue-green", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SwitchoverBlueGreen switches a database over to its green copy: POST /databases/{database_id}/blue-green/{deployment_id}/switchover.
// Scope: write.
func (s *DatabasesService) SwitchoverBlueGreen(ctx context.Context, databaseID string, deploymentID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/blue-green/"+url.PathEscape(deploymentID)+"/switchover", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelBlueGreen cancels a blue-green deployment: POST /databases/{database_id}/blue-green/{deployment_id}/cancel.
// Scope: write.
func (s *DatabasesService) CancelBlueGreen(ctx context.Context, databaseID string, deploymentID string, opts ...RequestOption) (*DatabaseBlueGreenDeployment, error) {
	var out DatabaseBlueGreenDeployment
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/blue-green/"+url.PathEscape(deploymentID)+"/cancel", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTemporaryLogin makes a 15-minute login that acts as one of the database's users: POST /databases/{database_id}/iam-token.
// Scope: write.
func (s *DatabasesService) CreateTemporaryLogin(ctx context.Context, databaseID string, req CreateDatabaseTemporaryLoginRequest, opts ...RequestOption) (*DatabaseTemporaryLogin, error) {
	var out DatabaseTemporaryLogin
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/iam-token", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Export starts an export of a database's data as a gzip-compressed SQL file: POST /databases/{database_id}/export.
// Scope: write.
func (s *DatabasesService) Export(ctx context.Context, databaseID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/databases/"+url.PathEscape(databaseID)+"/export", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListExports lists a database's exports and their download links: GET /databases/{database_id}/exports.
// Scope: read.
func (s *DatabasesService) ListExports(ctx context.Context, databaseID string, opts ...RequestOption) (*DatabaseExportList, error) {
	var out DatabaseExportList
	if err := s.c.Do(ctx, "GET", "/databases/"+url.PathEscape(databaseID)+"/exports", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
