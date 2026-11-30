package v1

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/utils/ptr"
)

func TestQdrantClusterSpecJSONOmitsUnsetOnDemandReplication(t *testing.T) {
	data, err := json.Marshal(QdrantClusterSpec{})

	assert.NoError(t, err)
	assert.NotContains(t, string(data), "onDemandReplication")
}

func TestValidate(t *testing.T) {
	testCases := []struct {
		name          string
		spec          QdrantClusterSpec
		expectedError error
	}{
		{
			name: "Storage size is not specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:    "100m",
					Memory: "128Mi",
				},
			},
			expectedError: fmt.Errorf("Spec.Resources.Storage error: quantities must match the regular expression '^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$'"),
		},
		{
			name: "Invalid storage size",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "128Mi",
					Storage: "foo",
				},
			},
			expectedError: fmt.Errorf("Spec.Resources.Storage error: quantities must match the regular expression '^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$'"),
		},
		{
			name: "CPU amount is not specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					Memory:  "128Mi",
					Storage: "2Gi",
				},
			},
			expectedError: fmt.Errorf("Spec.Resources.CPU error: quantities must match the regular expression '^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$'"),
		},

		{
			name: "Invalid CPU amount",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "foo",
					Memory:  "128Mi",
					Storage: "2Gi",
				},
			},
			expectedError: fmt.Errorf("Spec.Resources.CPU error: quantities must match the regular expression '^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$'"),
		},
		{
			name: "Memory amount  is not specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Storage: "2Gi",
				},
			},
			expectedError: fmt.Errorf("Spec.Resources.Memory error: quantities must match the regular expression '^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$'"),
		},
		{
			name: "Invalid Memory amount",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "foo",
					Storage: "2Gi",
				},
			},
			expectedError: fmt.Errorf("Spec.Resources.Memory error: quantities must match the regular expression '^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$'"),
		},
		{
			name: "No storage configuration",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
			},
			expectedError: nil,
		},
		{
			name: "Empty storage configuration",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
				Storage: &Storage{},
			},
			expectedError: nil,
		},
		{
			name: "Only VolumeAttributeClassName specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
				Storage: &Storage{
					VolumeAttributesClassName: ptr.To("foo"),
				},
			},
			expectedError: nil,
		},

		{
			name: "Both VolumeAttributeClassName and IOPS/Throughput specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
				Storage: &Storage{
					VolumeAttributesClassName: ptr.To("foo"),
					IOPS:                      ptr.To(10000),
					Throughput:                ptr.To(500),
				},
			},
			expectedError: fmt.Errorf(".spec.storage: can not specify both VolumeAttributesClassName and IOPS/Throughput"),
		},
		{
			name: "Only IOPS specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
				Storage: &Storage{
					IOPS: ptr.To(10000),
				},
			},
			expectedError: fmt.Errorf(".spec.storage: must specify both IOPS and Throughput"),
		},
		{
			name: "Only Throughput specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
				Storage: &Storage{
					Throughput: ptr.To(500),
				},
			},
			expectedError: fmt.Errorf(".spec.storage: must specify both IOPS and Throughput"),
		},
		{
			name: "Both IOPS/Throughput specified",
			spec: QdrantClusterSpec{
				Resources: Resources{
					CPU:     "100m",
					Memory:  "1Gi",
					Storage: "2Gi",
				},
				Storage: &Storage{
					IOPS:       ptr.To(10000),
					Throughput: ptr.To(500),
				},
			},
			expectedError: nil,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.spec.Validate()
			if tt.expectedError == nil {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.expectedError.Error())
			}
		})
	}
}

// TestRoutingSpecGetters pins the three-state contract. The false cases are the
// operationally important ones: a single tenant can carry most of a region's
// traffic, so an override has to be able to contradict the region default in
// either direction.
func TestRoutingSpecGetters(t *testing.T) {
	testCases := []struct {
		name                               string
		routing                            *RoutingSpec
		def                                bool
		wantLog, wantShared, wantDedicated bool
	}{
		{"nil spec follows the default (on)", nil, true, true, true, true},
		{"nil spec follows the default (off)", nil, false, false, false, false},
		{"empty spec follows the default", &RoutingSpec{}, true, true, true, true},
		{
			"false overrides an enabled default",
			&RoutingSpec{EnableAccessLog: ptr.To(false), Shared: ptr.To(false), Dedicated: ptr.To(false)},
			true, false, false, false,
		},
		{
			"true overrides a disabled default",
			&RoutingSpec{EnableAccessLog: ptr.To(true), Shared: ptr.To(true), Dedicated: ptr.To(true)},
			false, true, true, true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantLog, tc.routing.GetEnableAccessLog(tc.def))
			assert.Equal(t, tc.wantShared, tc.routing.GetShared(tc.def))
			assert.Equal(t, tc.wantDedicated, tc.routing.GetDedicated(tc.def))
		})
	}
}

func TestQdrantClusterSpecJSONOmitsUnsetRouting(t *testing.T) {
	data, err := json.Marshal(QdrantClusterSpec{})

	assert.NoError(t, err)
	assert.NotContains(t, string(data), "routing")
}

// TestSharedIndexingGetters pins the three-state contract: unset follows the
// region default, and an explicit value overrides it in either direction.
func TestSharedIndexingGetters(t *testing.T) {
	testCases := []struct {
		name   string
		config *QdrantConfiguration
		def    bool
		want   bool
	}{
		{"nil config follows the default (on)", nil, true, true},
		{"nil config follows the default (off)", nil, false, false},
		{"unset section follows the default", &QdrantConfiguration{}, true, true},
		{"unset enabled follows the default", &QdrantConfiguration{SharedIndexing: &SharedIndexingConfig{}}, true, true},
		{
			"false opts out of an enabled default",
			&QdrantConfiguration{SharedIndexing: &SharedIndexingConfig{Enabled: ptr.To(false)}},
			true, false,
		},
		{
			"true opts in to a disabled default",
			&QdrantConfiguration{SharedIndexing: &SharedIndexingConfig{Enabled: ptr.To(true)}},
			false, true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.config.GetSharedIndexing().GetEnabled(tc.def))
		})
	}
}

// TestSharedIndexingJSON checks that an unset override stays unset on the
// wire, and that an explicit false survives a round trip.
func TestSharedIndexingJSON(t *testing.T) {
	data, err := json.Marshal(QdrantConfiguration{})
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "shared_indexing")

	data, err = json.Marshal(QdrantConfiguration{SharedIndexing: &SharedIndexingConfig{}})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"shared_indexing":{}}`, string(data))

	var c QdrantConfiguration
	assert.NoError(t, json.Unmarshal([]byte(`{"shared_indexing":{"enabled":false}}`), &c))
	assert.NotNil(t, c.SharedIndexing.Enabled)
	assert.False(t, c.GetSharedIndexing().GetEnabled(true))
}

// TestRoutingSpecValidate covers the one combination that is an outage rather
// than a preference: with both load balancer kinds off, nothing publishes a
// listener for the cluster.
func TestRoutingSpecValidate(t *testing.T) {
	testCases := []struct {
		name    string
		routing *RoutingSpec
		wantErr bool
	}{
		{"nil is valid", nil, false},
		{"empty is valid", &RoutingSpec{}, false},
		{"shared only", &RoutingSpec{Shared: ptr.To(true), Dedicated: ptr.To(false)}, false},
		{"dedicated only", &RoutingSpec{Shared: ptr.To(false), Dedicated: ptr.To(true)}, false},
		{"both on is valid", &RoutingSpec{Shared: ptr.To(true), Dedicated: ptr.To(true)}, false},
		// Only one arm set cannot strand the cluster: the unset one still falls
		// back to the operator default.
		{"shared false alone", &RoutingSpec{Shared: ptr.To(false)}, false},
		{"dedicated false alone", &RoutingSpec{Dedicated: ptr.To(false)}, false},
		{"both false is rejected", &RoutingSpec{Shared: ptr.To(false), Dedicated: ptr.To(false)}, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.routing.Validate()
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

// TestQdrantClusterSpecValidateRejectsStrandedRouting proves the check is
// reachable from the entry point the operator actually calls.
func TestQdrantClusterSpecValidateRejectsStrandedRouting(t *testing.T) {
	spec := QdrantClusterSpec{
		// Resources must be valid or Validate returns before it reaches routing.
		Resources: Resources{CPU: "100m", Memory: "128Mi", Storage: "1Gi"},
		Routing:   &RoutingSpec{Shared: ptr.To(false), Dedicated: ptr.To(false)},
	}

	assert.ErrorContains(t, spec.Validate(), "cannot both be false")
}
