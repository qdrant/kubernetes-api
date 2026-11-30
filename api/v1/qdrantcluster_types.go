package v1

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

//goland:noinspection GoUnusedConst
const (
	KindQdrantCluster     = "QdrantCluster"
	ResourceQdrantCluster = "qdrantclusters"
)

//goland:noinspection GoUnusedConst
const (
	// RestartedAtAnnotationKey is the annotation key to trigger a restart.
	// The annotation should be placed on the QdrantCluster instance.
	// The value should be a [RFC3339 formatted] date.
	// If the value is updated it will retrigger the restart.
	// For historical reasons the key doesn't start with `operator.qdrant.com/`
	RestartedAtAnnotationKey = "restartedAt"
	// OnDemandReplicationRestartAnnotationKey is the annotation key to trigger an on-demand replication restart.
	// The annotation should be placed on the QdrantCluster instance.
	// The value should be a [RFC3339 formatted] date.
	// If the value is updated it will retrigger the restart.
	OnDemandReplicationRestartAnnotationKey = "operator.qdrant.com/on-demand-replication-restart"
	// RecreateNodeAnnotationKey is the annotation key to recreate a certain node.
	// The annotation should be placed on the pod created by the operator (for the node that need to be recreated).
	// It is allowed to add this annotation to multiple pods, the operator will handle them all.
	// The value should be non-empty, but is free to use, and will be used in Events.
	// This feature requires that the cluster-manager is enabled.
	RecreateNodeAnnotationKey = "operator.qdrant.com/recreate-node"
	// ReinitAnnotationKey is the annotation key to trigger reinitialization of the given cluster.
	// The annotation value is ignored and can be used to document why reinitialization is requested.
	ReinitAnnotationKey = "operator.qdrant.com/reinit"
	// BootstrapNodeAnnotationKey is annotation key to explicitely specify the bootstrap node.
	// This should be only used when automatically detected bootstrap node is in bad state.
	BootstrapNodeAnnotationKey = "operator.qdrant.com/bootstrap-node"
)

// GPUType specifies the type of GPU to use.
// +kubebuilder:validation:Enum=nvidia;amd
type GPUType string

//goland:noinspection GoUnusedConst
const (
	GPUTypeNvidia GPUType = "nvidia"
	GPUTypeAmd    GPUType = "amd"
)

// RebalanceStrategy specifies the strategy to use for automatically rebalancing shards the cluster.
// +kubebuilder:validation:Enum=by_count;by_size;by_count_and_size;disabled
type RebalanceStrategy string

//goland:noinspection GoUnusedConst
const (
	ByCount        RebalanceStrategy = "by_count"
	BySize         RebalanceStrategy = "by_size"
	ByCountAndSize RebalanceStrategy = "by_count_and_size"
	Disabled       RebalanceStrategy = "disabled"
)

// OnDemandReplicationType specifies the on-demand replication restart mode.
// +kubebuilder:validation:Enum=Off;Auto;On
type OnDemandReplicationType string

//goland:noinspection GoUnusedConst
const (
	OnDemandReplicationOff  OnDemandReplicationType = "Off"
	OnDemandReplicationAuto OnDemandReplicationType = "Auto"
	OnDemandReplicationOn   OnDemandReplicationType = "On"
)

// QdrantClusterSpec defines the desired state of QdrantCluster
// +kubebuilder:pruning:PreserveUnknownFields
type QdrantClusterSpec struct {
	// Id specifies the unique identifier of the cluster
	Id string `json:"id"`
	// Version specifies the version of Qdrant to deploy
	Version string `json:"version"`
	// Size specifies the desired number of Qdrant nodes in the cluster
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	Size int `json:"size"`
	// ServicePerNode specifies whether the cluster should start a dedicated service for each node.
	// +kubebuilder:default=true
	// +optional
	ServicePerNode *bool `json:"servicePerNode,omitempty"`
	// ClusterManager specifies whether to use the cluster manager for this cluster.
	// The Python-operator will deploy a dedicated cluster manager instance.
	// The Go-operator will use a shared instance.
	// If not set, the default will be taken from the operator config.
	// +optional
	ClusterManager *bool `json:"clusterManager,omitempty"`
	// Suspend specifies whether to suspend the cluster.
	// If enabled, the cluster will be suspended and all related resources will be removed except the PVCs.
	// +kubebuilder:default=false
	// +optional
	Suspend bool `json:"suspend,omitempty"`
	// Pauses specifies a list of pause request by developer for manual maintenance.
	// Operator will skip handling any changes in the CR if any pause request is present.
	// +optional
	Pauses []Pause `json:"pauses,omitempty"`
	// Image specifies the image to use for each Qdrant node.
	// +optional
	Image *QdrantImage `json:"image,omitempty"`
	// Resources specifies the resources to allocate for each Qdrant node.
	Resources Resources `json:"resources,omitempty"`
	// Security specifies the security context for each Qdrant node.
	// +optional
	Security *QdrantSecurityContext `json:"security,omitempty"`
	// Tolerations specifies the tolerations for each Qdrant node.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
	// NodeSelector specifies the node selector for each Qdrant node.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// Config specifies the Qdrant configuration setttings for the clusters.
	// +optional
	Config *QdrantConfiguration `json:"config,omitempty"`
	// Ingress specifies the ingress for the cluster.
	// +optional
	Ingress *Ingress `json:"ingress,omitempty"`
	// Routing specifies per-cluster overrides for how traffic reaches this
	// cluster. Each field falls back to the operator's region-wide default
	// when it is not set.
	// +optional
	Routing *RoutingSpec `json:"routing,omitempty"`
	// Service specifies the configuration of the Qdrant Kubernetes Service.
	// +optional
	Service *KubernetesService `json:"service,omitempty"`
	// GPU specifies GPU configuration for the cluster. If this field is not set, no GPU will be used.
	// +optional
	GPU *GPU `json:"gpu,omitempty"`
	// StatefulSet specifies the configuration of the Qdrant Kubernetes StatefulSet.
	// +optional
	StatefulSet *KubernetesStatefulSet `json:"statefulSet,omitempty"`
	// StorageClassNames specifies the storage class names for db and snapshots.
	// +optional
	StorageClassNames *StorageClassNames `json:"storageClassNames,omitempty"`
	// Storage specifies the storage specification for the PVCs of the cluster. If the field is not set, no configuration will be applied.
	// +optional
	Storage *Storage `json:"storage,omitempty"`
	// TopologySpreadConstraints specifies the topology spread constraints for the cluster.
	// +optional
	TopologySpreadConstraints *[]corev1.TopologySpreadConstraint `json:"topologySpreadConstraints,omitempty"`
	// PodDisruptionBudget specifies the pod disruption budget for the cluster.
	// +optional
	PodDisruptionBudget *policyv1.PodDisruptionBudgetSpec `json:"podDisruptionBudget,omitempty"`
	// RestartAllPodsConcurrently specifies whether to restart all pods concurrently (also called one-shot-restart).
	// If enabled, all the pods in the cluster will be restarted concurrently in situations where multiple pods
	// need to be restarted, like when RestartedAtAnnotationKey is added/updated or the Qdrant version needs to be upgraded.
	// This helps sharded but not replicated clusters to reduce downtime to a possible minimum during restart.
	// If unset, the operator is going to restart nodes concurrently if none of the collections if replicated.
	// +optional
	RestartAllPodsConcurrently *bool `json:"restartAllPodsConcurrently,omitempty"`
	// OnDemandReplication specifies the on-demand replication restart mode.
	// Off (default): Normal restart behavior. Pods are restarted directly.
	// Auto: The operator checks telemetry for non-replicated shards. If found, uses the recreate-node flow.
	// On: Always uses the recreate-node flow for eligible restart triggers.
	// +kubebuilder:default=Off
	// +optional
	OnDemandReplication OnDemandReplicationType `json:"onDemandReplication,omitempty"`
	// If StartupDelaySeconds is set (> 0), an additional 'sleep <value>' will be emitted to the pod startup.
	// The sleep will be added when a pod is restarted, it will not force any pod to restart.
	// This feature can be used for debugging the core, e.g. if a pod is in crash loop, it provided a way
	// to inspect the attached storage.
	// +optional
	StartupDelaySeconds *int `json:"startupDelaySeconds,omitempty"`
	// RebalanceStrategy specifies the strategy to use for automaticially rebalancing shards the cluster.
	// Cluster-manager needs to be enabled for this feature to work.
	// +optional
	RebalanceStrategy *RebalanceStrategy `json:"rebalanceStrategy,omitempty"`
	// ReadClusters specifies the read clusters for this cluster to synchronize.
	// Cluster-manager needs to be enabled for this feature to work.
	// +optional
	ReadClusters []ReadCluster `json:"readClusters,omitempty"`
	// WriteCluster specifies the write cluster for this cluster. This configures the NetworkPolicy to allow egress to the write cluster.
	// +optional
	WriteCluster *WriteCluster `json:"writeCluster,omitempty"`
	// MultiAZ indicates that this cluster spans multiple availability zones
	// and traffic should be kept same-zone where possible. When true, the
	// operator propagates the flag to the generated QdrantClusterRouting so
	// the route-manager enables zone-aware load balancing on the Envoy
	// clusters that front this Qdrant cluster.
	// +kubebuilder:default=false
	// +optional
	MultiAZ bool `json:"multiAZ,omitempty"`
}

// Validate if there are incorrect settings in the CRD
func (s QdrantClusterSpec) Validate() error {
	if err := s.Resources.Validate("Spec.Resources"); err != nil {
		return err
	}
	// Validate Storage configurations
	if err := s.Storage.Validate(); err != nil {
		return err
	}
	// Validate routing overrides
	if err := s.Routing.Validate(); err != nil {
		return err
	}
	return nil
}

// GetServicePerNode get the service per node, taking the default (true) into concideration
func (s QdrantClusterSpec) GetServicePerNode() bool {
	if s.ServicePerNode == nil {
		return true
	}
	return *s.ServicePerNode
}

type ReadCluster struct {
	// Id specifies the unique identifier of the read cluster
	Id string `json:"id"`
}

type WriteCluster struct {
	// Id specifies the unique identifier of the write cluster
	Id string `json:"id"`
}

type GPU struct {
	// GPUType specifies the type of the GPU to use. If set, GPU indexing is enabled.
	// +kubebuilder:validation:Enum=nvidia;amd
	GPUType GPUType `json:"gpuType"`
	// ForceHalfPrecision for `f32` values while indexing.
	// `f16` conversion will take place
	// only inside GPU memory and won't affect storage type.
	// +kubebuilder:default=false
	ForceHalfPrecision bool `json:"forceHalfPrecision"`
	// DeviceFilter for GPU devices by hardware name. Case-insensitive.
	// List of substrings to match against the gpu device name.
	// Example: [- "nvidia"]
	// If not specified, all devices are accepted.
	// +kubebuilder:validation:MinItems:=1
	// +optional
	DeviceFilter []string `json:"deviceFilter,omitempty"`
	// Devices is a List of explicit GPU devices to use.
	// If host has multiple GPUs, this option allows to select specific devices
	// by their index in the list of found devices.
	// If `deviceFilter` is set, indexes are applied after filtering.
	// If not specified, all devices are accepted.
	// +kubebuilder:validation:MinItems:=1
	// +optional
	Devices []string `json:"devices,omitempty"`
	// ParallelIndexes is the number of parallel indexes to run on the GPU.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum:=1
	// +optional
	ParallelIndexes int `json:"parallelIndexes,omitempty"`
	// GroupsCount is the amount of used vulkan "groups" of GPU.
	// In other words, how many parallel points can be indexed by GPU.
	// Optimal value might depend on the GPU model.
	// Proportional, but doesn't necessary equal to the physical number of warps.
	// Do not change this value unless you know what you are doing.
	// +optional
	// +kubebuilder:validation:Minimum:=1
	GroupsCount int `json:"groupsCount,omitempty"`
	// AllowIntegrated specifies whether to allow integrated GPUs to be used.
	// +kubebuilder:default=false
	AllowIntegrated bool `json:"allowIntegrated"`
}

func (g *GPU) GetGPUType() GPUType {
	if g == nil {
		return ""
	}
	return g.GPUType
}

type KubernetesService struct {
	// Type specifies the type of the Service: "ClusterIP", "NodePort", "LoadBalancer".
	// +kubebuilder:default="ClusterIP"
	// +optional
	Type corev1.ServiceType `json:"type,omitempty"`
	// Annotations specifies the annotations for the Service.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// LoadBalancerSourceRanges specifies the allowed CIDR source ranges for the loadBalancer Service.
	// +optional
	LoadBalancerSourceRanges []string `json:"loadBalancerSourceRanges,omitempty"`
}

func (s *KubernetesService) GetType() corev1.ServiceType {
	if s == nil {
		return corev1.ServiceTypeClusterIP
	}
	return s.Type
}

func (s *KubernetesService) GetAnnotations() map[string]string {
	if s == nil {
		return nil
	}
	return s.Annotations
}

type KubernetesStatefulSet struct {
	// Annotations specifies the annotations for the StatefulSet.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// Pods  specifies the configuration of the Pods of the Qdrant StatefulSet.
	// +optional
	Pods *KubernetesPod `json:"pods,omitempty"`
}

func (kss *KubernetesStatefulSet) GetPods() *KubernetesPod {
	if kss == nil {
		return nil
	}
	return kss.Pods
}

type KubernetesPod struct {
	// Annotations specifies the annotations for the Pods.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// Labels specifies the labels for the Pods.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// ExtraEnv specifies the extra environment variables for the Pods.
	// +optional
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
}

func (kp *KubernetesPod) GetAnnotations() map[string]string {
	if kp == nil {
		return nil
	}
	return kp.Annotations
}

func (kp *KubernetesPod) GetLabels() map[string]string {
	if kp == nil {
		return nil
	}
	return kp.Labels
}

func (kp *KubernetesPod) GetExtraEnv() []corev1.EnvVar {
	if kp == nil {
		return nil
	}
	return kp.ExtraEnv
}

type Pause struct {
	// Owner specifies the owner of the pause request.
	Owner string `json:"owner,omitempty"`
	// Reason specifies the reason for the pause request.
	Reason string `json:"reason,omitempty"`
	// CreationTimestamp specifies the time when the pause request was created.
	CreationTimestamp string `json:"creationTimestamp,omitempty"`
}

type QdrantImage struct {
	// Repository specifies the repository of the Qdrant image.
	// If not specified defaults the config of the operator (or qdrant/qdrant if not specified in operator).
	// +optional
	Repository *string `json:"repository,omitempty"`
	// PullPolicy specifies the image pull policy for the Qdrant image.
	// If not specified defaults the config of the operator (or IfNotPresent if not specified in operator).
	// +optional
	PullPolicy *corev1.PullPolicy `json:"pullPolicy,omitempty"`
	// PullSecretName specifies the pull secret for the Qdrant image.
	// +optional
	PullSecretName *string `json:"pullSecretName,omitempty"`
}

func (qi *QdrantImage) GetRepository() *string {
	if qi == nil {
		return nil
	}
	return qi.Repository
}

func (qi *QdrantImage) GetPullPolicy() *corev1.PullPolicy {
	if qi == nil {
		return nil
	}
	return qi.PullPolicy
}

func (qi *QdrantImage) GetImagePullSecrets() *string {
	if qi == nil {
		return nil
	}
	return qi.PullSecretName
}

type Resources struct {
	// CPU specifies the CPU limit for each Qdrant node.
	CPU string `json:"cpu,omitempty"`
	// Memory specifies the memory limit for each Qdrant node.
	Memory string `json:"memory,omitempty"`
	// Storage specifies the storage amount for each Qdrant node.
	Storage string `json:"storage,omitempty"`
	// Requests specifies the resource requests for each Qdrant node.
	// +optional
	Requests ResourceRequests `json:"requests,omitempty"`
}

// Validate if there are incorrect settings in the CRD
func (s Resources) Validate(base string) error {
	if _, err := resource.ParseQuantity(s.CPU); err != nil {
		return fmt.Errorf("%s.CPU error: %w", base, err)
	}
	if _, err := resource.ParseQuantity(s.Memory); err != nil {
		return fmt.Errorf("%s.Memory error: %w", base, err)
	}
	if _, err := resource.ParseQuantity(s.Storage); err != nil {
		return fmt.Errorf("%s.Storage error: %w", base, err)
	}
	if err := s.Requests.Validate(base + ".Request"); err != nil {
		return err
	}
	return nil
}

func (r Resources) GetRequestCPU() string {
	if r.Requests.CPU != "" {
		return r.Requests.CPU
	}
	return r.CPU
}

func (r Resources) GetRequestMemory() string {
	if r.Requests.Memory != "" {
		return r.Requests.Memory
	}
	return r.Memory
}

type ResourceRequests struct {
	// CPU specifies the CPU request for each Qdrant node.
	// +optional
	CPU string `json:"cpu,omitempty"`
	// Memory specifies the memory request for each Qdrant node.
	// +optional
	Memory string `json:"memory,omitempty"`
}

// Validate if there are incorrect settings in the CRD
func (s ResourceRequests) Validate(base string) error {
	if s.CPU != "" {
		if _, err := resource.ParseQuantity(s.CPU); err != nil {
			return fmt.Errorf("%s.CPU error: %w", base, err)
		}
	}
	if s.Memory != "" {
		if _, err := resource.ParseQuantity(s.Memory); err != nil {
			return fmt.Errorf("%s.Memory error: %w", base, err)
		}
	}
	return nil
}

type QdrantSecurityContext struct {
	// User specifies the user to run the Qdrant process as.
	User int64 `json:"user,omitempty"`
	// Group specifies the group to run the Qdrant process as.
	Group int64 `json:"group,omitempty"`
	// FsGroup specifies file system group to run the Qdrant process as.
	// +optional
	FsGroup *int64 `json:"fsGroup,omitempty"`
}

func (c *QdrantSecurityContext) GetUser() *int64 {
	if c == nil {
		return nil
	}
	return &c.User
}

func (c *QdrantSecurityContext) GetGroup() *int64 {
	if c == nil {
		return nil
	}
	return &c.Group
}

func (c *QdrantSecurityContext) GetFsGroup() *int64 {
	if c == nil {
		return nil
	}
	return c.FsGroup
}

type QdrantConfiguration struct {
	// Collection specifies the default collection configuration for Qdrant.
	// +optional
	Collection *QdrantConfigurationCollection `json:"collection,omitempty"`
	// LogLevel specifies the log level for Qdrant.
	// +optional
	LogLevel *string `json:"log_level,omitempty"`
	// Service specifies the service level configuration for Qdrant.
	// +optional
	Service *QdrantConfigurationService `json:"service,omitempty"`
	// TLS specifies the TLS configuration for Qdrant.
	// +optional
	TLS *QdrantConfigurationTLS `json:"tls,omitempty"`
	// Storage specifies the storage configuration for Qdrant.
	// +optional
	Storage *StorageConfig `json:"storage,omitempty"`
	// Inference configuration. This is used in Qdrant Managed Cloud only. If not set Inference is not available to this cluster.
	// +optional
	Inference *InferenceConfig `json:"inference,omitempty"`
	// SharedIndexing overrides the region default for shared indexing on this cluster.
	// This is used in Qdrant Managed Cloud only. If not set, the region default from the
	// operator settings applies.
	// +optional
	SharedIndexing *SharedIndexingConfig `json:"shared_indexing,omitempty"`
	// Audit specifies the audit logging configuration for Qdrant.
	// +optional
	Audit *AuditConfig `json:"audit,omitempty"`
}

type InferenceConfig struct {
	// Enabled specifies whether to enable inference for the cluster or not.
	// +kubebuilder:default=false
	// +optional
	Enabled bool `json:"enabled"`
}

// SharedIndexingConfig specifies the per-cluster shared indexing override.
type SharedIndexingConfig struct {
	// Enabled specifies whether shared indexing is enabled for the cluster.
	// If unset, the region default from the operator settings applies.
	// If true, the cluster opts in; if false, the cluster opts out.
	// Even when enabled, the operator turns shared indexing on only for supported
	// Qdrant versions and when the cluster can run it.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
}

// GetEnabled returns whether shared indexing is enabled for this cluster,
// falling back to def when the cluster does not override it.
func (c *SharedIndexingConfig) GetEnabled(def bool) bool {
	if c == nil || c.Enabled == nil {
		return def
	}
	return *c.Enabled
}

// AuditRotation specifies the rotation interval for audit log files.
// +kubebuilder:validation:Enum=daily;hourly
type AuditRotation string

const (
	AuditRotationDaily  AuditRotation = "daily"
	AuditRotationHourly AuditRotation = "hourly"
)

// AuditOutput specifies where audit log entries are written.
// +kubebuilder:validation:Enum=file;stdout;stderr;file_and_stdout;file_and_stderr
type AuditOutput string

const (
	AuditOutputFile          AuditOutput = "file"
	AuditOutputStdout        AuditOutput = "stdout"
	AuditOutputStderr        AuditOutput = "stderr"
	AuditOutputFileAndStdout AuditOutput = "file_and_stdout"
	AuditOutputFileAndStderr AuditOutput = "file_and_stderr"
)

// AuditConfig specifies the audit logging configuration for Qdrant.
type AuditConfig struct {
	// Enabled specifies whether to enable audit logging.
	// +kubebuilder:default=false
	// +optional
	Enabled bool `json:"enabled"`
	// Dir specifies the directory to write audit log files into.
	// Default is `./storage/audit`
	// +optional
	Dir *string `json:"dir,omitempty"`
	// Rotation specifies the rotation interval: "daily" (default) or "hourly".
	// +kubebuilder:default=daily
	// +optional
	Rotation *AuditRotation `json:"rotation,omitempty"`
	// MaxLogFiles specifies the maximum number of rotated audit log files to keep.
	// Older files are deleted when a new log file is created. Default: 7.
	// +kubebuilder:default=7
	// +kubebuilder:validation:Minimum=1
	// +optional
	MaxLogFiles *int64 `json:"max_log_files,omitempty"`
	// Output specifies where audit log entries are written: "file", "stdout",
	// "stderr", "file_and_stdout" or "file_and_stderr". If unset, Qdrant
	// defaults to "file". No CRD default is set, so existing resources are
	// not changed when the CRD is updated.
	// Dir, Rotation and MaxLogFiles only apply when the output includes file.
	// Requires Qdrant v1.20.0 or later; ignored on older versions.
	// +optional
	Output *AuditOutput `json:"output,omitempty"`
	// TrustForwardedHeaders specifies whether to use X-Forwarded-For header to
	// determine the client address recorded in audit log entries. Only enable
	// this when running behind a trusted reverse proxy or load balancer.
	// Default is false.
	// +optional
	TrustForwardedHeaders bool `json:"trust_forwarded_headers"`
}

type StorageConfig struct {
	// Performance configuration
	// +optional
	Performance *StoragePerformanceConfig `json:"performance,omitempty"`
	// MaxCollections represents the maximal number of collections allowed to be created.
	// It can be set for Qdrant version >= 1.14.1
	// Default to 1000 if omitted and Qdrant version >= 1.15.0
	// +optional
	// +kubebuilder:validation:Minimum:=1
	MaxCollections *uint `json:"maxCollections,omitempty"`
	// Snapshots stores Qdrant snapshots in object storage instead of on the
	// per-node snapshot volume. Without it, the operator keeps the snapshot volume.
	// Setting it moves only new snapshots. The operator copies snapshots that are
	// already on the snapshot volume only when its snapshot migration setting is on.
	// The operator renders it as Qdrant's storage.snapshots_config.
	// Requires Qdrant v1.16.0 or later.
	// +optional
	Snapshots *SnapshotsConfig `json:"snapshots,omitempty"`
}

func (c *StorageConfig) GetSnapshots() *SnapshotsConfig {
	if c == nil {
		return nil
	}
	return c.Snapshots
}

// SnapshotsConfig selects exactly one object storage backend for Qdrant snapshots.
// +kubebuilder:validation:XValidation:rule="has(self.s3)",message="exactly one snapshot storage backend must be set"
type SnapshotsConfig struct {
	// S3 stores snapshots in Amazon S3 or an S3-compatible store.
	// +optional
	S3 *SnapshotsS3Config `json:"s3,omitempty"`
}

func (c *SnapshotsConfig) GetS3() *SnapshotsS3Config {
	if c == nil {
		return nil
	}
	return c.S3
}

// SnapshotsS3Config holds the S3 settings for Qdrant snapshot storage.
type SnapshotsS3Config struct {
	// Bucket is the name of the bucket that stores the snapshots.
	// +kubebuilder:validation:MinLength=1
	Bucket string `json:"bucket"`
	// Region is the region of the bucket.
	// +optional
	Region *string `json:"region,omitempty"`
	// EndpointURL is the URL of the S3 API. Set it for an S3-compatible store or a proxy.
	// +optional
	EndpointURL *string `json:"endpoint_url,omitempty"`
	// Prefix is the key prefix under which Qdrant stores snapshots in the bucket.
	// Requires Qdrant v1.19.2 or later.
	// +optional
	Prefix *string `json:"prefix,omitempty"`
	// TimeoutSec is the timeout of one request, body included, in seconds.
	// Qdrant uses 30 seconds when it is unset.
	// Requires Qdrant v1.20.0 or later. Older versions do not get it.
	// +optional
	// +kubebuilder:validation:Minimum=1
	TimeoutSec *uint `json:"timeout_sec,omitempty"`
	// ConnectTimeoutSec is the timeout to open a connection, in seconds.
	// Requires Qdrant v1.20.0 or later. Older versions do not get it.
	// +optional
	// +kubebuilder:validation:Minimum=1
	ConnectTimeoutSec *uint `json:"connect_timeout_sec,omitempty"`
	// MaxRetries is how many times Qdrant retries a failed request. A download
	// that outlives the request timeout resumes on each retry. 0 disables retries.
	// Requires Qdrant v1.20.0 or later. Older versions do not get it.
	// +optional
	MaxRetries *uint `json:"max_retries,omitempty"`
	// RetryTimeoutSec is how long Qdrant keeps retrying after the first attempt,
	// in seconds.
	// Requires Qdrant v1.20.0 or later. Older versions do not get it.
	// +optional
	RetryTimeoutSec *uint `json:"retry_timeout_sec,omitempty"`
	// Credentials selects how Qdrant authenticates to the store. Without it, Qdrant
	// uses the pod's own cloud identity.
	// +optional
	Credentials *SnapshotsS3Credentials `json:"credentials,omitempty"`
}

func (c *SnapshotsS3Config) GetCredentials() *SnapshotsS3Credentials {
	if c == nil {
		return nil
	}
	return c.Credentials
}

// SnapshotsS3Credentials holds at most one way to authenticate to the store.
// It holds references to Secrets only, never credential values.
// +kubebuilder:validation:XValidation:rule="!(has(self.secretRef) && has(self.containerCredentials))",message="at most one of secretRef and containerCredentials may be set"
type SnapshotsS3Credentials struct {
	// SecretRef references static access keys in Secrets in the QdrantCluster namespace.
	// +optional
	SecretRef *SnapshotsS3SecretRef `json:"secretRef,omitempty"`
	// ContainerCredentials fetches expiring credentials from an HTTP endpoint, sending
	// the contents of a token file as the Authorization header.
	// +optional
	ContainerCredentials *SnapshotsContainerCredentials `json:"containerCredentials,omitempty"`
}

func (c *SnapshotsS3Credentials) GetSecretRef() *SnapshotsS3SecretRef {
	if c == nil {
		return nil
	}
	return c.SecretRef
}

func (c *SnapshotsS3Credentials) GetContainerCredentials() *SnapshotsContainerCredentials {
	if c == nil {
		return nil
	}
	return c.ContainerCredentials
}

// SnapshotsS3SecretRef references the Secret keys that hold static S3 access keys.
type SnapshotsS3SecretRef struct {
	// AccessKeyID references the Secret key that holds the access key ID.
	AccessKeyID corev1.SecretKeySelector `json:"accessKeyId"`
	// SecretAccessKey references the Secret key that holds the secret access key.
	SecretAccessKey corev1.SecretKeySelector `json:"secretAccessKey"`
}

// SnapshotsContainerCredentials configures an ECS-style credentials endpoint.
type SnapshotsContainerCredentials struct {
	// URI is the credentials endpoint that Qdrant calls.
	// +kubebuilder:validation:MinLength=1
	URI string `json:"uri"`
	// TokenSecretRef references the Secret, in the QdrantCluster namespace, whose
	// `token` key holds the token that Qdrant sends to the endpoint.
	TokenSecretRef corev1.LocalObjectReference `json:"tokenSecretRef"`
}

// IOUringMode specifies the async I/O mode, supported from Qdrant v1.19.0.
// +kubebuilder:validation:Enum=auto;disabled
type IOUringMode string

//goland:noinspection GoUnusedConst
const (
	// IOUringAuto uses io_uring for every structure in the cold memory tier.
	IOUringAuto IOUringMode = "auto"
	// IOUringDisabled turns io_uring off entirely.
	IOUringDisabled IOUringMode = "disabled"
)

type StoragePerformanceConfig struct {
	// OptimizerCPUBudget defines the number of CPU allocation.
	// If 0 - auto selection, keep 1 or more CPUs unallocated depending on CPU size
	// If negative - subtract this number of CPUs from the available CPUs.
	// If positive - use this exact number of CPUs.
	// +optional
	OptimizerCPUBudget *int64 `json:"optimizer_cpu_budget,omitempty"`
	// AsyncScorer enables io_uring when rescoring
	// +optional
	AsyncScorer *bool `json:"async_scorer,omitempty"`
	// IOUring selects the async I/O mode, supported from Qdrant v1.19.0.
	// When set it overrides AsyncScorer.
	// +optional
	IOUring *IOUringMode `json:"io_uring,omitempty"`
}

func (c *QdrantConfiguration) GetService() *QdrantConfigurationService {
	if c == nil {
		return nil
	}
	return c.Service
}

func (c *QdrantConfiguration) GetTLS() *QdrantConfigurationTLS {
	if c == nil {
		return nil
	}
	return c.TLS
}

func (c *QdrantConfiguration) GetStorage() *StorageConfig {
	if c == nil {
		return nil
	}
	return c.Storage
}

func (c *QdrantConfiguration) GetSharedIndexing() *SharedIndexingConfig {
	if c == nil {
		return nil
	}
	return c.SharedIndexing
}

type QdrantConfigurationCollection struct {
	// ReplicationFactor specifies the default number of replicas of each shard
	// +optional
	ReplicationFactor *int64 `json:"replication_factor,omitempty"`
	// WriteConsistencyFactor specifies how many replicas should apply the operation to consider it successful
	// +optional
	WriteConsistencyFactor *int64 `json:"write_consistency_factor,omitempty"`
	// Vectors specifies the default parameters for vectors
	// +optional
	Vectors *QdrantConfigurationCollectionVectors `json:"vectors,omitempty"`
	// StrictMode specifies the strict mode configuration for the collection
	// +optional
	StrictMode *QdrantConfigurationCollectionStrictMode `json:"strict_mode,omitempty"`
}

type QdrantConfigurationCollectionStrictMode struct {
	// MaxPayloadIndexCount represents the maximal number of payload indexes allowed to be created.
	// It can be set for Qdrant version >= 1.16.0
	// Default to 100 if omitted and Qdrant version >= 1.16.0
	// +optional
	// +kubebuilder:validation:Minimum:=1
	MaxPayloadIndexCount *uint `json:"max_payload_index_count,omitempty"`
}

type QdrantConfigurationCollectionVectors struct {
	// OnDisk specifies whether vectors should be stored in memory or on disk.
	// +optional
	OnDisk *bool `json:"on_disk,omitempty"`
}

type QdrantConfigurationService struct {
	// ApiKey for the qdrant instance
	// +optional
	ApiKey *QdrantSecretKeyRef `json:"api_key,omitempty"`
	// ReadOnlyApiKey for the qdrant instance
	// +optional
	ReadOnlyApiKey *QdrantSecretKeyRef `json:"read_only_api_key,omitempty"`
	// JwtRbac specifies whether to enable jwt rbac for the qdrant instance
	// Default is false
	// +optional
	JwtRbac *bool `json:"jwt_rbac,omitempty"`
	// HideJwtDashboard specifies whether to hide the JWT dashboard of the embedded UI
	// Default is false
	// +optional
	HideJwtDashboard *bool `json:"hide_jwt_dashboard,omitempty"`
	// EnableTLS specifies whether to enable tls for the qdrant instance
	// Default is false
	// +optional
	EnableTLS *bool `json:"enable_tls,omitempty"`
	// MaxRequestSizeMb specifies them maximum size of POST data in a single request in megabytes
	// Default, if not set is 32 (MB)
	// +optional
	MaxRequestSizeMb *int64 `json:"max_request_size_mb,omitempty"`
}

func (c *QdrantConfigurationService) GetApiKey() *QdrantSecretKeyRef {
	if c == nil {
		return nil
	}
	return c.ApiKey
}

func (c *QdrantConfigurationService) GetReadOnlyApiKey() *QdrantSecretKeyRef {
	if c == nil {
		return nil
	}
	return c.ReadOnlyApiKey
}

func (c *QdrantConfigurationService) GetJwtRbac() bool {
	if c == nil || c.JwtRbac == nil {
		return false
	}
	return *c.JwtRbac
}

func (c *QdrantConfigurationService) GetHideJwtDashboard() bool {
	if c == nil || c.HideJwtDashboard == nil {
		return false
	}
	return *c.HideJwtDashboard
}

func (c *QdrantConfigurationService) GetEnableTLS() bool {
	if c == nil || c.EnableTLS == nil {
		return false
	}
	return *c.EnableTLS
}

func (c *QdrantConfigurationService) GetMaxRequestSizeMb() int64 {
	if c == nil || c.MaxRequestSizeMb == nil {
		return 32
	}
	return *c.MaxRequestSizeMb
}

type QdrantSecretKeyRef struct {
	// SecretKeyRef to the secret containing data to configure the qdrant instance
	// +optional
	SecretKeyRef *corev1.SecretKeySelector `json:"secretKeyRef,omitempty"`
}

func (r *QdrantSecretKeyRef) GetQdrantSecretKeyRef() *corev1.SecretKeySelector {
	if r == nil {
		return nil
	}
	return r.SecretKeyRef
}

type QdrantConfigurationTLS struct {
	// Reference to the secret containing the server certificate chain file
	// +optional
	Cert *QdrantSecretKeyRef `json:"cert,omitempty"`
	// Reference to the secret containing the server private key file
	// +optional
	Key *QdrantSecretKeyRef `json:"key,omitempty"`
	// Reference to the secret containing the CA certificate file
	// +optional
	CaCert *QdrantSecretKeyRef `json:"caCert,omitempty"`
}

func (c *QdrantConfigurationTLS) GetCert() *QdrantSecretKeyRef {
	if c == nil {
		return nil
	}
	return c.Cert
}

func (c *QdrantConfigurationTLS) GetCaCert() *QdrantSecretKeyRef {
	if c == nil {
		return nil
	}
	return c.CaCert
}

func (c *QdrantConfigurationTLS) GetKey() *QdrantSecretKeyRef {
	if c == nil {
		return nil
	}
	return c.Key
}

type Ingress struct {
	// Enabled specifies whether to enable ingress for the cluster or not.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// Annotations specifies annotations for the ingress.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// IngressClassName specifies the name of the ingress class
	// +optional
	IngressClassName *string `json:"ingressClassName,omitempty"`
	// Host specifies the host for the ingress.
	// +optional
	Host string `json:"host,omitempty"`
	// TLS specifies whether to enable tls for the ingress.
	// The default depends on the ingress provider:
	// - KubernetesIngress: False
	// - NginxIngress: False
	// - QdrantCloudTraefik: Depending on the config.tls setting of the operator.
	// +optional
	TLS *bool `json:"tls,omitempty"`
	// TLSSecretName specifies the name of the secret containing the tls certificate.
	// +optional
	TLSSecretName string `json:"tlsSecretName,omitempty"`
	// NGINX specifies the nginx ingress specific configurations.
	// +optional
	NGINX *NGINXConfig `json:"nginx,omitempty"`
	// Traefik specifies the traefik ingress specific configurations.
	// +optional
	Traefik *TraefikConfig `json:"traefik,omitempty"`
}

func (i *Ingress) GetAnnotations() map[string]string {
	if i == nil {
		return nil
	}
	return i.Annotations
}

func (i *Ingress) GetIngressClassName() *string {
	if i == nil {
		return nil
	}
	return i.IngressClassName
}

func (i *Ingress) GetTls(def bool) bool {
	if i == nil || i.TLS == nil {
		return def
	}
	return *i.TLS
}

func (i *Ingress) GetNGINX() *NGINXConfig {
	if i == nil {
		return nil
	}
	return i.NGINX
}

func (i *Ingress) GetTraefik() *TraefikConfig {
	if i == nil {
		return nil
	}
	return i.Traefik
}

// RoutingSpec holds per-cluster routing overrides.
//
// Every field is three-state: nil means "use the default the operator supplies",
// true and false override it in either direction. Each getter takes that default
// as an argument, so a field can be backed by region-wide config without any
// change here — EnableAccessLog already is, and Shared/Dedicated can be later.
//
// The operator must resolve every field to a concrete value before it reaches
// QdrantClusterRouting: the routing data plane reads those with
// refs.DerefPointer, so a nil Shared arrives as false, which means "exclude from
// shared routing" rather than "unset".
type RoutingSpec struct {
	// EnableAccessLog enables the (proxy) access log for this cluster.
	// If unset, the region-wide operator config default applies.
	// +optional
	EnableAccessLog *bool `json:"enableAccessLog,omitempty"`
	// Shared indicates the cluster uses (at least one) shared loadbalancer.
	// If unset, the operator default applies, which is currently true for every
	// region.
	// +optional
	Shared *bool `json:"shared,omitempty"`
	// Dedicated indicates the cluster uses (at least one) dedicated loadbalancer.
	// If unset, the operator default applies, which is currently false for every
	// region.
	// +optional
	Dedicated *bool `json:"dedicated,omitempty"`
}

// Validate rejects routing overrides that would leave the cluster with no path
// to it at all.
//
// Shared and Dedicated both false is not a degraded mode, it is an outage: the
// cluster is skipped when the shared load balancer's routes are collected, and
// dedicated routing is refused outright, so nothing publishes a listener for it.
// Rejecting the combination here means it is caught when the CR is admitted
// rather than when traffic stops.
func (r *RoutingSpec) Validate() error {
	if r == nil {
		return nil
	}
	if r.Shared != nil && !*r.Shared && r.Dedicated != nil && !*r.Dedicated {
		return fmt.Errorf("spec.routing: shared and dedicated cannot both be false, " +
			"the cluster would have no load balancer to reach it")
	}
	return nil
}

// GetEnableAccessLog returns whether the access log is enabled for this
// cluster, falling back to def when the cluster does not override it.
func (r *RoutingSpec) GetEnableAccessLog(def bool) bool {
	if r == nil || r.EnableAccessLog == nil {
		return def
	}
	return *r.EnableAccessLog
}

// GetShared returns whether the cluster uses a shared loadbalancer, falling
// back to def when the cluster does not override it.
func (r *RoutingSpec) GetShared(def bool) bool {
	if r == nil || r.Shared == nil {
		return def
	}
	return *r.Shared
}

// GetDedicated returns whether the cluster uses a dedicated loadbalancer,
// falling back to def when the cluster does not override it.
func (r *RoutingSpec) GetDedicated(def bool) bool {
	if r == nil || r.Dedicated == nil {
		return def
	}
	return *r.Dedicated
}

type NGINXConfig struct {
	// AllowedSourceRanges specifies the allowed CIDR source ranges for the ingress.
	// +optional
	AllowedSourceRanges []string `json:"allowedSourceRanges,omitempty"`
	// GRPCHost specifies the host name for the GRPC ingress.
	// +optional
	GRPCHost *string `json:"grpcHost,omitempty"`
}

func (c *NGINXConfig) GetAllowedSourceRanges() []string {
	if c == nil {
		return nil
	}
	return c.AllowedSourceRanges
}

func (c *NGINXConfig) GetGrpcHost() *string {
	if c == nil {
		return nil
	}
	return c.GRPCHost
}

type TraefikConfig struct {
	// AllowedSourceRanges specifies the allowed CIDR source ranges for the ingress.
	// +optional
	AllowedSourceRanges []string `json:"allowedSourceRanges,omitempty"`
	// EntryPoints is the list of traefik entry points to use for the ingress route.
	// If nothing is set, it will take the entryPoints configured in the operator config.
	EntryPoints []string `json:"entryPoints,omitempty"`
}

func (c *TraefikConfig) GetAllowedSourceRanges() []string {
	if c == nil {
		return nil
	}
	return c.AllowedSourceRanges
}

type StorageClassNames struct {
	// DB specifies the storage class name for db volume.
	// +optional
	DB *string `json:"db,omitempty"`
	// Snapshots specifies the storage class name for snapshots volume.
	// +optional
	Snapshots *string `json:"snapshots,omitempty"`
}

func (n *StorageClassNames) GetDB() *string {
	if n == nil {
		return nil
	}
	return n.DB
}

func (n *StorageClassNames) GetSnapshots() *string {
	if n == nil {
		return nil
	}
	return n.Snapshots
}

type Storage struct {
	// VolumeAttributesClassName specifies VolumeAttributeClass name to use for the storage PVCs
	// +optional
	VolumeAttributesClassName *string `json:"volumeAttributesClassName,omitempty"`
	// VolumeSnapshotClassName specifies the VolumeSnapshotClass used when creating
	// VolumeSnapshot resources for this cluster's backups.
	// +optional
	VolumeSnapshotClassName *string `json:"volumeSnapshotClassName,omitempty"`
	// IOPS defines the IOPS number to configure for the storage PVCs
	// +optional
	IOPS *int `json:"iops,omitempty"`
	// Throughput defines the throughput number in MB/s for the storage PVCs
	// +optional
	Throughput *int `json:"throughput,omitempty"`
	// AdditionalVolumes specifies additional volumes to add to the Qdrant Pods.
	// +optional
	AdditionalVolumes []corev1.Volume `json:"additionalVolumes,omitempty"`
	// AdditionalVolumeClaimTemplates specifies volumeClaimTemplates to create for each Qdrant Pod.
	// These are added in addition to the default storage and snapshot PVCs created by the operator.
	// +optional
	AdditionalVolumeClaimTemplates []PersistentVolumeClaimTemplate `json:"additionalVolumeClaimTemplates,omitempty"`
	// AdditionalVolumeMounts specifies additional volumeMounts to add to the Qdrant container.
	// +optional
	AdditionalVolumeMounts []corev1.VolumeMount `json:"additionalVolumeMounts,omitempty"`
}

// GetVolumeSnapshotClassName returns the VolumeSnapshotClass name used for this cluster's backups.
func (s *Storage) GetVolumeSnapshotClassName() *string {
	if s == nil {
		return nil
	}
	return s.VolumeSnapshotClassName
}

type PersistentVolumeClaimTemplate struct {
	Metadata TemplateMetadata `json:"metadata,omitempty"`

	// spec defines the desired characteristics of a volume requested by a pod author.
	// More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims
	// +optional
	Spec corev1.PersistentVolumeClaimSpec `json:"spec,omitempty"`
}

type TemplateMetadata struct {
	// Name must be unique within a namespace. Is required when creating resources, although
	// some resources may allow a client to request the generation of an appropriate name
	// automatically. Name is primarily intended for creation idempotence and configuration
	// definition.
	// Cannot be updated.
	// More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names
	// +optional
	Name string `json:"name,omitempty" protobuf:"bytes,1,opt,name=name"`
	// Map of string keys and values that can be used to organize and categorize
	// (scope and select) objects. May match selectors of replication controllers
	// and services.
	// More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels
	// +optional
	Labels map[string]string `json:"labels,omitempty" protobuf:"bytes,11,rep,name=labels"`
	// Annotations is an unstructured key value map stored with a resource that may be
	// set by external tools to store and retrieve arbitrary metadata. They are not
	// queryable and should be preserved when modifying objects.
	// More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations
	// +optional
	Annotations map[string]string `json:"annotations,omitempty" protobuf:"bytes,12,rep,name=annotations"`
}

// Validate storage configurations
func (s *Storage) Validate() error {
	if s == nil {
		return nil
	}
	// User can specify either VolumeAttributesClassName or both IOPS and Throughput
	if s.VolumeAttributesClassName != nil {
		// Both IOPS and Throughput must be nil
		if s.Throughput != nil || s.IOPS != nil {
			return fmt.Errorf(".spec.storage: can not specify both VolumeAttributesClassName and IOPS/Throughput")
		}
		return nil
	}
	// Must specify either both IOPS and Throughput or none
	if (s.IOPS == nil && s.Throughput == nil) || (s.IOPS != nil && s.Throughput != nil) {
		return nil
	}
	return fmt.Errorf(".spec.storage: must specify both IOPS and Throughput")
}

type ClusterPhase string

//goland:noinspection GoUnusedConst
const (
	ClusterActiveStateSuffix = "ing"
	ClusterFailedStatePrefix = "FailedTo"

	ClusterCreating       ClusterPhase = "Creating"
	ClusterFailedToCreate ClusterPhase = "FailedToCreate"

	ClusterUpdating       ClusterPhase = "Updating"
	ClusterFailedToUpdate ClusterPhase = "FailedToUpdate"

	ClusterScaling   ClusterPhase = "Scaling"
	ClusterUpgrading ClusterPhase = "Upgrading"

	ClusterSuspending      ClusterPhase = "Suspending"
	ClusterSuspended       ClusterPhase = "Suspended"
	ClusterFailedToSuspend ClusterPhase = "FailedToSuspend"

	ClusterResuming       ClusterPhase = "Resuming"
	ClusterFailedToResume ClusterPhase = "FailedToResume"

	ClusterHealthy           ClusterPhase = "Healthy"
	ClusterNotReady          ClusterPhase = "NotReady"
	ClusterRecoveryMode      ClusterPhase = "RecoveryMode"
	ClusterManualMaintenance ClusterPhase = "ManualMaintenance"
)

type ClusterCondition string

//goland:noinspection GoUnusedConst
const (
	ClusterConditionAcceptingConnection ClusterCondition = "AcceptingConnection"
	ClusterConditionRecoveryMode        ClusterCondition = "RecoveryMode"
)

// GlobalQuotaConfigStatus records the complete quota configuration owned by the
// operator. It contains the defaults last applied by the operator, or adopted
// when Qdrant already had those same defaults. It is not a live copy of
// Qdrant's current quota state. The fields stay together because the quotas API
// replaces the complete configuration.
type GlobalQuotaConfigStatus struct {
	// Enabled records whether quotas were enabled in the last applied
	// configuration.
	Enabled bool `json:"enabled"`

	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	// MaxResidentMemoryPercent records the resident-memory limit in the last
	// applied configuration.
	MaxResidentMemoryPercent uint8 `json:"maxResidentMemoryPercent"`

	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	// MaxDiskUsagePercent records the disk-usage limit in the last applied
	// configuration.
	MaxDiskUsagePercent uint8 `json:"maxDiskUsagePercent"`
}

// GlobalQuotasStatus records the last quota configuration applied by the
// operator. A nil QdrantClusterStatus.GlobalQuotas means ownership has not
// been established yet.
type GlobalQuotasStatus struct {
	// LastApplied is the complete quota configuration from the operator's last
	// action.
	LastApplied GlobalQuotaConfigStatus `json:"lastApplied"`
}

// QdrantClusterStatus defines the observed state of QdrantCluster
// +kubebuilder:pruning:PreserveUnknownFields
type QdrantClusterStatus struct {
	// Phase specifies the phase of the cluster
	// +optional
	Phase ClusterPhase `json:"phase,omitempty"`
	// Reason specifies the reason for the phase of the cluster
	// +optional
	Reason string `json:"reason,omitempty"`
	// AvailableNodes specifies the number of available nodes in the cluster
	// +optional
	AvailableNodes int `json:"availableNodes,omitempty"`
	// AvailableNodeIndexes specifies the indexes of the individual nodes in the cluster
	// The number of indexes should be equal with the AvailableNodes field.
	// NOTE: these indexes are NOT guaranteed to be the contiguous range 0..Size-1.
	// New indexes are allocated monotonically (always above the current maximum) and are
	// never re-compacted, so after repeated scale-up-then-scale-down rounds (e.g.
	// on-demand-replication-restart or version upgrades) the indexes - and the per-index
	// pod names and PVCs - can grow well beyond Spec.Size. This is expected behavior:
	// indexes are reserved-not-reused to avoid colliding with not-yet-reclaimed PVCs/PVs
	// and lingering consensus peers from a prior occupant of the same index. Consumers
	// must treat this slice as the source of truth and must not assume contiguous ordinals.
	// +optional
	AvailableNodeIndexes []int `json:"availableNodeIndexes,omitempty"`
	// DeleteInProgessNodeIndexes specifies the indexes of the nodes in the cluster which are in progress of deleting and required to be deleted.
	// The indexes in this field are part of the AvailableNodeIndexes as well and cannot be re-used anymore before they are fully dropped.
	// Meaning that if the cluster-manager has (async) started the process of deleting nodes, due to a scale-down, there is no way to revert this operaton.
	// If the cluster want to scale-up concurrently (aka the delete is in progress), new nodes are required to accomplish.
	// +optional
	DeleteInProgessNodeIndexes []int `json:"deleteInProgressNodeIndexes,omitempty"`
	// If set the operator will scale down 1 peer and reset the bool.
	// If you want to remove more then 1 peer, you need to repeat setting this bool
	// +optional
	ScaleDownAllowed bool `json:"scaleDownAllowed,omitempty"`
	// The node index used in a scale down (see ScaleDownAllowed)
	// If this field is not set the last index in AvailableNodeIndexes will be used.
	ScaleDownNodeIndex *int `json:"ScaleDownNodeIndex,omitempty"`
	// Conditions specifies the conditions of different checks on the cluster
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// Nodes specifies the status of the nodes in the cluster
	// +optional
	Nodes map[string]NodeStatus `json:"nodes,omitempty"`
	// The next time to invoke the cluster-manager in UTC
	// +optional
	NextClusterManagerInvocation metav1.Time `json:"nextClusterManagerInvocation,omitempty"`
	// The version (to be) used in the cluster.
	// This version can differ from the spec, because version updates need to be done in order (see `update-path` annotation)
	// +optional
	Version string `json:"version,omitempty"`
	// The last response from the cluster-manager manage endpoint
	// +optional
	ClusterManagerReponse *ClusterManagerReponse `json:"clusterManagerResponse,omitempty"`
	// CurrentNodes contains the count of existing nodes (used as replicas for PodDisruptionBudget)
	// +optional
	CurrentNodes *int `json:"currentNodes,omitempty"`
	// Selector is the label query to find the pods (used as status for PodDisruptionBudget)
	// +optional
	Selector *string `json:"selector,omitempty"`
	// GlobalQuotas records the quota configuration last applied by the
	// operator.
	// +optional
	GlobalQuotas *GlobalQuotasStatus `json:"globalQuotas,omitempty"`
}

type ClusterManagerReponse struct {
	// Status of the last response
	// +optional
	Status string `json:"status,omitempty"`
	// Description contains additional information about the last response
	// +optional
	Description string `json:"description,omitempty"`
}

type KubernetesEventInfo struct {
	// Event message
	// +optional
	Message string `json:"message,omitempty"`
	// Event reason
	// +optional
	Reason string `json:"reason,omitempty"`
	// How many times the event has occurred
	// +optional
	Count int32 `json:"count,omitempty"`
	// The first time the event was seen
	// +optional
	FirstTimestamp metav1.Time `json:"firstTimestamp,omitempty"`
	// The last time the event was seen
	// +optional
	LastTimestamp metav1.Time `json:"lastTimestamp,omitempty"`
}

type NodeStatus struct {
	// Name specifies the name of the node
	// +optional
	Name string `json:"name,omitempty"`
	// StartedAt specifies the time when the node started (in RFC3339 format)
	// +optional
	StartedAt string `json:"started_at,omitempty"`
	// States specifies the condition states of the node
	// +optional
	State map[corev1.PodConditionType]corev1.ConditionStatus `json:"state,omitempty"`
	// Version specifies the version of Qdrant running on the node
	// +optional
	Version string `json:"version,omitempty"`
	// Reports if qdrant node responded to liveness request (before readiness).
	// This is needed to beter report recovery process to the user.
	// +optional
	Liveness bool `json:"liveness,omitempty"`
	// The availibility zone the node is running in.
	// +optional
	Zone *string `json:"zone,omitempty"`

	// Status phase of the Pod of the node
	// +optional
	PodPhase corev1.PodPhase `json:"podPhase,omitempty"`
	// Conditions of the Pod of the node
	// +optional
	PodConditions []corev1.PodCondition `json:"podConditions,omitempty"`
	// Status message of the Pod of the node
	// +optional
	PodMessage string `json:"podMessage,omitempty"`
	// Status reason of the Pod of the node
	// +optional
	PodReason string `json:"podReason,omitempty"`
	// Details container statuses of the Pod of the node
	// +optional
	ContainerStatuses []corev1.ContainerStatus `json:"containerStatuses,omitempty"`
	// Recent Kubernetes Events related to the Pod of the node
	// Events that happened in the last 30 minutes are stored.
	// +optional
	PodEvents []KubernetesEventInfo `json:"events,omitempty"`

	// The number of times the main qdrant container has been restarted.
	// +optional
	RestartCount int32 `json:"restartCount,omitempty"`

	// Status of the database storage PVC
	// +optional
	DatabasePVCStatus NodePVCStatus `json:"databasePVCStatus,omitempty"`
	// Status of the snapshots storage PVC
	// +optional
	SnapshotsPVCStatus NodePVCStatus `json:"snapshotsPVCStatus,omitempty"`
	// SnapshotBackend is where the node stores Qdrant snapshots.
	// +optional
	SnapshotBackend SnapshotBackend `json:"snapshotBackend,omitempty"`
	// SnapshotMigration reports the copy of the node's old snapshot volume into
	// object storage, or, after a rollback, the copy back to the snapshot volume.
	// It is set only where the operator runs that migration.
	// +optional
	SnapshotMigration *NodeSnapshotMigration `json:"snapshotMigration,omitempty"`
}

// SnapshotBackend is where a node stores Qdrant snapshots.
// +kubebuilder:validation:Enum=volume;object
type SnapshotBackend string

const (
	// SnapshotBackendVolume stores snapshots on the node's snapshot volume.
	SnapshotBackendVolume SnapshotBackend = "volume"
	// SnapshotBackendObject stores snapshots in object storage.
	SnapshotBackendObject SnapshotBackend = "object"
)

// SnapshotMigrationState is the state of a node's snapshot migration.
// +kubebuilder:validation:Enum=pending;migrated;pvcDeleted;restoring
type SnapshotMigrationState string

const (
	// SnapshotMigrationPending means the old snapshot volume is not fully copied yet.
	SnapshotMigrationPending SnapshotMigrationState = "pending"
	// SnapshotMigrationMigrated means every snapshot is copied and verified.
	SnapshotMigrationMigrated SnapshotMigrationState = "migrated"
	// SnapshotMigrationPVCDeleted means the old snapshot PVC is deleted.
	SnapshotMigrationPVCDeleted SnapshotMigrationState = "pvcDeleted"
	// SnapshotMigrationRestoring means the node left object storage, and the
	// snapshots in object storage are not fully copied back to its snapshot volume yet.
	SnapshotMigrationRestoring SnapshotMigrationState = "restoring"
)

// NodeSnapshotMigration reports the migration of a node's old snapshot volume.
type NodeSnapshotMigration struct {
	// State is the current migration state.
	State SnapshotMigrationState `json:"state"`
	// MigratedAt is when every snapshot was copied and verified.
	// +optional
	MigratedAt *metav1.Time `json:"migratedAt,omitempty"`
}

type NodePVCStatus struct {
	// Name of the StorageClass used by the PVC
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`
	// Status phase of the PVC
	// +optional
	Phase corev1.PersistentVolumeClaimPhase `json:"phase,omitempty"`
	// Conditions of the PVC
	// +optional
	Conditions []corev1.PersistentVolumeClaimCondition `json:"conditions,omitempty"`
	// Recent Kubernetes Events related to the PVC
	// Events that happened in the last 30 minutes are stored.
	// +optional
	Events []KubernetesEventInfo `json:"events,omitempty"`
	// capacity represents the actual resources of the underlying volume.
	// +optional
	Capacity corev1.ResourceList `json:"capacity,omitempty"`
	// currentVolumeAttributesClassName is the current name of the VolumeAttributesClass the PVC is using.
	// When unset, there is no VolumeAttributeClass applied to this PersistentVolumeClaim
	// +optional
	CurrentVolumeAttributesClassName *string `json:"currentVolumeAttributesClassName,omitempty"`
	// ModifyVolumeStatus represents the status object of ControllerModifyVolume operation.
	// When this is unset, there is no ModifyVolume operation being attempted.
	// +optional
	ModifyVolumeStatus *corev1.ModifyVolumeStatus `json:"modifyVolumeStatus,omitempty"`
}

//+kubebuilder:object:root=true
// +kubebuilder:resource:path=qdrantclusters,singular=qdrantcluster,shortName=qc;qcs
// +kubebuilder:printcolumn:name="Nodes",type=integer,JSONPath=`.spec.size`
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.spec.version`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.size,statuspath=.status.currentNodes,selectorpath=.status.selector

// QdrantCluster is the Schema for the qdrantclusters API
type QdrantCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   QdrantClusterSpec   `json:"spec,omitempty"`
	Status QdrantClusterStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// QdrantClusterList contains a list of QdrantCluster
type QdrantClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []QdrantCluster `json:"items"`
}

func init() {
	registerTypes(&QdrantCluster{}, &QdrantClusterList{})
}
