# API Reference

## Packages
- [auth.qdrant.io/v1alpha1](#authqdrantiov1alpha1)
- [qdrant.io/v1](#qdrantiov1)
- [routing.qdrant.io/v1alpha1](#routingqdrantiov1alpha1)


## auth.qdrant.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the qdrant.io v1alpha1 API group

### Resource Types
- [APIAuthentication](#apiauthentication)



#### APIAuthentication



APIAuthentication is a configuration for authenticating against Qdrant clusters.



_Appears in:_
- [APIAuthenticationList](#apiauthenticationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `auth.qdrant.io/v1alpha1` | | |
| `kind` _string_ | `APIAuthentication` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[APIAuthenticationSpec](#apiauthenticationspec)_ |  |  |  |




#### APIAuthenticationSpec



APIAuthenticationSpec describes the configuration for authenticating against Qdrant clusters.



_Appears in:_
- [APIAuthentication](#apiauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sha512` _string_ | SHA512 hash of an API key. |  | MaxLength: 128 <br />MinLength: 128 <br />Optional: \{\} <br /> |
| `clusterIDs` _string array_ | List of cluster IDs for which the API key is valid |  |  |



## qdrant.io/v1

Package v1 contains API Schema definitions for the qdrant.io v1 API group

### Resource Types
- [QdrantCloudRegion](#qdrantcloudregion)
- [QdrantCloudRegionList](#qdrantcloudregionlist)
- [QdrantCluster](#qdrantcluster)
- [QdrantClusterList](#qdrantclusterlist)
- [QdrantClusterRestore](#qdrantclusterrestore)
- [QdrantClusterRestoreList](#qdrantclusterrestorelist)
- [QdrantClusterScheduledSnapshot](#qdrantclusterscheduledsnapshot)
- [QdrantClusterScheduledSnapshotList](#qdrantclusterscheduledsnapshotlist)
- [QdrantClusterSnapshot](#qdrantclustersnapshot)
- [QdrantClusterSnapshotList](#qdrantclustersnapshotlist)
- [QdrantEntity](#qdrantentity)
- [QdrantEntityList](#qdrantentitylist)
- [QdrantNodePoolDefault](#qdrantnodepooldefault)
- [QdrantNodePoolDefaultList](#qdrantnodepooldefaultlist)
- [QdrantNodePoolVersion](#qdrantnodepoolversion)
- [QdrantNodePoolVersionList](#qdrantnodepoolversionlist)
- [QdrantRelease](#qdrantrelease)
- [QdrantReleaseList](#qdrantreleaselist)



#### AuditConfig



AuditConfig specifies the audit logging configuration for Qdrant.



_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether to enable audit logging. | false | Optional: \{\} <br /> |
| `dir` _string_ | Dir specifies the directory to write audit log files into.<br />Default is `./storage/audit` |  | Optional: \{\} <br /> |
| `rotation` _[AuditRotation](#auditrotation)_ | Rotation specifies the rotation interval: "daily" (default) or "hourly". | daily | Enum: [daily hourly] <br />Optional: \{\} <br /> |
| `max_log_files` _integer_ | MaxLogFiles specifies the maximum number of rotated audit log files to keep.<br />Older files are deleted when a new log file is created. Default: 7. | 7 | Minimum: 1 <br />Optional: \{\} <br /> |
| `output` _[AuditOutput](#auditoutput)_ | Output specifies where audit log entries are written: "file", "stdout",<br />"stderr", "file_and_stdout" or "file_and_stderr". If unset, Qdrant<br />defaults to "file". No CRD default is set, so existing resources are<br />not changed when the CRD is updated.<br />Dir, Rotation and MaxLogFiles only apply when the output includes file.<br />Requires Qdrant v1.20.0 or later; ignored on older versions. |  | Enum: [file stdout stderr file_and_stdout file_and_stderr] <br />Optional: \{\} <br /> |
| `trust_forwarded_headers` _boolean_ | TrustForwardedHeaders specifies whether to use X-Forwarded-For header to<br />determine the client address recorded in audit log entries. Only enable<br />this when running behind a trusted reverse proxy or load balancer.<br />Default is false. |  | Optional: \{\} <br /> |


#### AuditOutput

_Underlying type:_ _string_

AuditOutput specifies where audit log entries are written.

_Validation:_
- Enum: [file stdout stderr file_and_stdout file_and_stderr]

_Appears in:_
- [AuditConfig](#auditconfig)

| Field | Description |
| --- | --- |
| `file` |  |
| `stdout` |  |
| `stderr` |  |
| `file_and_stdout` |  |
| `file_and_stderr` |  |


#### AuditRotation

_Underlying type:_ _string_

AuditRotation specifies the rotation interval for audit log files.

_Validation:_
- Enum: [daily hourly]

_Appears in:_
- [AuditConfig](#auditconfig)

| Field | Description |
| --- | --- |
| `daily` |  |
| `hourly` |  |




#### ClusterManagerReponse







_Appears in:_
- [QdrantClusterStatus](#qdrantclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ | Description contains additional information about the last response |  | Optional: \{\} <br /> |


#### ClusterPhase

_Underlying type:_ _string_





_Appears in:_
- [QdrantClusterStatus](#qdrantclusterstatus)

| Field | Description |
| --- | --- |
| `Creating` |  |
| `FailedToCreate` |  |
| `Updating` |  |
| `FailedToUpdate` |  |
| `Scaling` |  |
| `Upgrading` |  |
| `Suspending` |  |
| `Suspended` |  |
| `FailedToSuspend` |  |
| `Resuming` |  |
| `FailedToResume` |  |
| `Healthy` |  |
| `NotReady` |  |
| `RecoveryMode` |  |
| `ManualMaintenance` |  |


#### ComponentPhase

_Underlying type:_ _string_





_Appears in:_
- [ComponentStatus](#componentstatus)

| Field | Description |
| --- | --- |
| `Ready` |  |
| `NotReady` |  |
| `Unknown` |  |
| `NotFound` |  |


#### ComponentReference







_Appears in:_
- [QdrantCloudRegionSpec](#qdrantcloudregionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | APIVersion is the group and version of the component being referenced. |  |  |
| `kind` _string_ | Kind is the type of component being referenced |  |  |
| `name` _string_ | Name is the name of component being referenced |  |  |
| `namespace` _string_ | Namespace is the namespace of component being referenced. |  |  |
| `markedForDeletion` _boolean_ | MarkedForDeletion specifies whether the component is marked for deletion |  | Optional: \{\} <br /> |


#### ComponentStatus







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name specifies the name of the component |  |  |
| `namespace` _string_ | Namespace specifies the namespace of the component |  |  |
| `version` _string_ | Version specifies the version of the component |  | Optional: \{\} <br /> |
| `phase` _[ComponentPhase](#componentphase)_ | Phase specifies the current phase of the component |  |  |
| `message` _string_ | Message specifies the info explaining the current phase of the component |  | Optional: \{\} <br /> |


#### EntityPhase

_Underlying type:_ _string_





_Appears in:_
- [QdrantEntityStatus](#qdrantentitystatus)

| Field | Description |
| --- | --- |
| `Creating` |  |
| `Ready` |  |
| `Updating` |  |
| `Failing` |  |
| `Deleting` |  |
| `Deleted` |  |


#### EntityResult

_Underlying type:_ _string_

EntityResult is the last result from the invocation to a manager



_Appears in:_
- [QdrantEntityStatusResult](#qdrantentitystatusresult)

| Field | Description |
| --- | --- |
| `Ok` |  |
| `Pending` |  |
| `Error` |  |


#### GPU







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `gpuType` _[GPUType](#gputype)_ | GPUType specifies the type of the GPU to use. If set, GPU indexing is enabled. |  | Enum: [nvidia amd] <br /> |
| `forceHalfPrecision` _boolean_ | ForceHalfPrecision for `f32` values while indexing.<br />`f16` conversion will take place<br />only inside GPU memory and won't affect storage type. | false |  |
| `deviceFilter` _string array_ | DeviceFilter for GPU devices by hardware name. Case-insensitive.<br />List of substrings to match against the gpu device name.<br />Example: [- "nvidia"]<br />If not specified, all devices are accepted. |  | MinItems: 1 <br />Optional: \{\} <br /> |
| `devices` _string array_ | Devices is a List of explicit GPU devices to use.<br />If host has multiple GPUs, this option allows to select specific devices<br />by their index in the list of found devices.<br />If `deviceFilter` is set, indexes are applied after filtering.<br />If not specified, all devices are accepted. |  | MinItems: 1 <br />Optional: \{\} <br /> |
| `parallelIndexes` _integer_ | ParallelIndexes is the number of parallel indexes to run on the GPU. | 1 | Minimum: 1 <br />Optional: \{\} <br /> |
| `groupsCount` _integer_ | GroupsCount is the amount of used vulkan "groups" of GPU.<br />In other words, how many parallel points can be indexed by GPU.<br />Optimal value might depend on the GPU model.<br />Proportional, but doesn't necessary equal to the physical number of warps.<br />Do not change this value unless you know what you are doing. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `allowIntegrated` _boolean_ | AllowIntegrated specifies whether to allow integrated GPUs to be used. | false |  |


#### GPUType

_Underlying type:_ _string_

GPUType specifies the type of GPU to use.

_Validation:_
- Enum: [nvidia amd]

_Appears in:_
- [GPU](#gpu)

| Field | Description |
| --- | --- |
| `nvidia` |  |
| `amd` |  |


#### GlobalQuotaConfigStatus



GlobalQuotaConfigStatus records the complete quota configuration owned by the
operator. It contains the defaults last applied by the operator, or adopted
when Qdrant already had those same defaults. It is not a live copy of
Qdrant's current quota state. The fields stay together because the quotas API
replaces the complete configuration.



_Appears in:_
- [GlobalQuotasStatus](#globalquotasstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled records whether quotas were enabled in the last applied<br />configuration. |  |  |
| `maxResidentMemoryPercent` _integer_ | MaxResidentMemoryPercent records the resident-memory limit in the last<br />applied configuration. |  | Maximum: 100 <br />Minimum: 1 <br /> |
| `maxDiskUsagePercent` _integer_ | MaxDiskUsagePercent records the disk-usage limit in the last applied<br />configuration. |  | Maximum: 100 <br />Minimum: 1 <br /> |


#### GlobalQuotasStatus



GlobalQuotasStatus records the last quota configuration applied by the
operator. A nil QdrantClusterStatus.GlobalQuotas means ownership has not
been established yet.



_Appears in:_
- [QdrantClusterStatus](#qdrantclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lastApplied` _[GlobalQuotaConfigStatus](#globalquotaconfigstatus)_ | LastApplied is the complete quota configuration from the operator's last<br />action. |  |  |


#### HelmRelease







_Appears in:_
- [QdrantCloudRegionSpec](#qdrantcloudregionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `markedForDeletionAt` _string_ | MarkedForDeletionAt specifies the time when the helm release was marked for deletion |  | Optional: \{\} <br /> |
| `object` _[HelmRelease](#helmrelease)_ | Object specifies the helm release object |  | EmbeddedResource: \{\} <br /> |


#### HelmRepository







_Appears in:_
- [QdrantCloudRegionSpec](#qdrantcloudregionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `markedForDeletionAt` _string_ | MarkedForDeletionAt specifies the time when the helm repository was marked for deletion |  | Optional: \{\} <br /> |
| `object` _[HelmRepository](#helmrepository)_ | Object specifies the helm repository object |  | EmbeddedResource: \{\} <br /> |


#### IOUringMode

_Underlying type:_ _string_

IOUringMode specifies the async I/O mode, supported from Qdrant v1.19.0.

_Validation:_
- Enum: [auto disabled]

_Appears in:_
- [StoragePerformanceConfig](#storageperformanceconfig)

| Field | Description |
| --- | --- |
| `auto` | IOUringAuto uses io_uring for every structure in the cold memory tier.<br /> |
| `disabled` | IOUringDisabled turns io_uring off entirely.<br /> |


#### InferenceConfig







_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether to enable inference for the cluster or not. | false | Optional: \{\} <br /> |


#### Ingress







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether to enable ingress for the cluster or not. |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations specifies annotations for the ingress. |  | Optional: \{\} <br /> |
| `ingressClassName` _string_ | IngressClassName specifies the name of the ingress class |  | Optional: \{\} <br /> |
| `host` _string_ | Host specifies the host for the ingress. |  | Optional: \{\} <br /> |
| `tls` _boolean_ | TLS specifies whether to enable tls for the ingress.<br />The default depends on the ingress provider:<br />- KubernetesIngress: False<br />- NginxIngress: False<br />- QdrantCloudTraefik: Depending on the config.tls setting of the operator. |  | Optional: \{\} <br /> |
| `tlsSecretName` _string_ | TLSSecretName specifies the name of the secret containing the tls certificate. |  | Optional: \{\} <br /> |
| `nginx` _[NGINXConfig](#nginxconfig)_ | NGINX specifies the nginx ingress specific configurations. |  | Optional: \{\} <br /> |
| `traefik` _[TraefikConfig](#traefikconfig)_ | Traefik specifies the traefik ingress specific configurations. |  | Optional: \{\} <br /> |


#### KubernetesDistribution

_Underlying type:_ _string_





_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description |
| --- | --- |
| `unknown` |  |
| `aws` |  |
| `gcp` |  |
| `azure` |  |
| `do` |  |
| `scaleway` |  |
| `openshift` |  |
| `linode` |  |
| `civo` |  |
| `oci` |  |
| `ovhcloud` |  |
| `stackit` |  |
| `vultr` |  |
| `k3s` |  |


#### KubernetesEventInfo







_Appears in:_
- [NodePVCStatus](#nodepvcstatus)
- [NodeStatus](#nodestatus)
- [VolumeSnapshotInfo](#volumesnapshotinfo)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `message` _string_ | Event message |  | Optional: \{\} <br /> |
| `reason` _string_ | Event reason |  | Optional: \{\} <br /> |
| `count` _integer_ | How many times the event has occurred |  | Optional: \{\} <br /> |
| `firstTimestamp` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#time-v1-meta)_ | The first time the event was seen |  | Optional: \{\} <br /> |
| `lastTimestamp` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#time-v1-meta)_ | The last time the event was seen |  | Optional: \{\} <br /> |


#### KubernetesPod







_Appears in:_
- [KubernetesStatefulSet](#kubernetesstatefulset)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `annotations` _object (keys:string, values:string)_ | Annotations specifies the annotations for the Pods. |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:string)_ | Labels specifies the labels for the Pods. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#envvar-v1-core) array_ | ExtraEnv specifies the extra environment variables for the Pods. |  | Optional: \{\} <br /> |


#### KubernetesService







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ServiceType](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#servicetype-v1-core)_ | Type specifies the type of the Service: "ClusterIP", "NodePort", "LoadBalancer". | ClusterIP | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations specifies the annotations for the Service. |  | Optional: \{\} <br /> |
| `loadBalancerSourceRanges` _string array_ | LoadBalancerSourceRanges specifies the allowed CIDR source ranges for the loadBalancer Service. |  | Optional: \{\} <br /> |


#### KubernetesStatefulSet







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `annotations` _object (keys:string, values:string)_ | Annotations specifies the annotations for the StatefulSet. |  | Optional: \{\} <br /> |
| `pods` _[KubernetesPod](#kubernetespod)_ | Pods  specifies the configuration of the Pods of the Qdrant StatefulSet. |  | Optional: \{\} <br /> |


#### MetricSource

_Underlying type:_ _string_





_Appears in:_
- [Monitoring](#monitoring)

| Field | Description |
| --- | --- |
| `kubelet` |  |
| `api` |  |


#### Monitoring







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cAdvisorMetricSource` _[MetricSource](#metricsource)_ | CAdvisorMetricSource specifies the cAdvisor metric source |  | Optional: \{\} <br /> |
| `nodeMetricSource` _[MetricSource](#metricsource)_ | NodeMetricSource specifies the node metric source |  | Optional: \{\} <br /> |


#### NGINXConfig







_Appears in:_
- [Ingress](#ingress)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowedSourceRanges` _string array_ | AllowedSourceRanges specifies the allowed CIDR source ranges for the ingress. |  | Optional: \{\} <br /> |
| `grpcHost` _string_ | GRPCHost specifies the host name for the GRPC ingress. |  | Optional: \{\} <br /> |


#### NodeInfo







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name specifies the name of the node |  |  |
| `region` _string_ | Region specifies the region of the node |  | Optional: \{\} <br /> |
| `zone` _string_ | Zone specifies the zone of the node |  | Optional: \{\} <br /> |
| `instanceType` _string_ | InstanceType specifies the instance type of the node |  | Optional: \{\} <br /> |
| `arch` _string_ | Arch specifies the CPU architecture of the node |  | Optional: \{\} <br /> |
| `capacity` _[NodeResourceInfo](#noderesourceinfo)_ | Capacity specifies the capacity of the node |  |  |
| `allocatable` _[NodeResourceInfo](#noderesourceinfo)_ | Allocatable specifies the allocatable resources of the node |  |  |


#### NodePVCStatus







_Appears in:_
- [NodeStatus](#nodestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `storageClassName` _string_ | Name of the StorageClass used by the PVC |  | Optional: \{\} <br /> |
| `phase` _[PersistentVolumeClaimPhase](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#persistentvolumeclaimphase-v1-core)_ | Status phase of the PVC |  | Optional: \{\} <br /> |
| `conditions` _[PersistentVolumeClaimCondition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#persistentvolumeclaimcondition-v1-core) array_ | Conditions of the PVC |  | Optional: \{\} <br /> |
| `events` _[KubernetesEventInfo](#kuberneteseventinfo) array_ | Recent Kubernetes Events related to the PVC<br />Events that happened in the last 30 minutes are stored. |  | Optional: \{\} <br /> |
| `capacity` _[ResourceList](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#resourcelist-v1-core)_ | capacity represents the actual resources of the underlying volume. |  | Optional: \{\} <br /> |
| `currentVolumeAttributesClassName` _string_ | currentVolumeAttributesClassName is the current name of the VolumeAttributesClass the PVC is using.<br />When unset, there is no VolumeAttributeClass applied to this PersistentVolumeClaim |  | Optional: \{\} <br /> |
| `modifyVolumeStatus` _[ModifyVolumeStatus](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#modifyvolumestatus-v1-core)_ | ModifyVolumeStatus represents the status object of ControllerModifyVolume operation.<br />When this is unset, there is no ModifyVolume operation being attempted. |  | Optional: \{\} <br /> |


#### NodePoolEndOfLife



NodePoolEndOfLife describes when a node pool version is scheduled for retirement.



_Appears in:_
- [QdrantNodePoolVersionSpec](#qdrantnodepoolversionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `date` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#time-v1-meta)_ | Date the version is retired or will be retiring.<br />Can be a date in the future. |  |  |
| `severity` _[NodePoolEndOfLifeSeverity](#nodepoolendoflifeseverity)_ | Severity of the end-of-life signal. | Normal | Enum: [Normal Critical] <br />Optional: \{\} <br /> |


#### NodePoolEndOfLifeSeverity

_Underlying type:_ _string_

NodePoolEndOfLifeSeverity indicates how urgently a node pool version should be retired.



_Appears in:_
- [NodePoolEndOfLife](#nodepoolendoflife)

| Field | Description |
| --- | --- |
| `Normal` |  |
| `Critical` |  |


#### NodeResourceInfo







_Appears in:_
- [NodeInfo](#nodeinfo)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cpu` _string_ | CPU specifies the CPU resources of the node |  |  |
| `memory` _string_ | Memory specifies the memory resources of the node |  |  |
| `pods` _string_ | Pods specifies the pods resources of the node |  |  |
| `ephemeralStorage` _string_ | EphemeralStorage specifies the ephemeral storage resources of the node |  |  |


#### NodeSnapshotMigration



NodeSnapshotMigration reports the migration of a node's old snapshot volume.



_Appears in:_
- [NodeStatus](#nodestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `state` _[SnapshotMigrationState](#snapshotmigrationstate)_ | State is the current migration state. |  | Enum: [pending migrated pvcDeleted restoring] <br /> |
| `migratedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#time-v1-meta)_ | MigratedAt is when every snapshot was copied and verified. |  | Optional: \{\} <br /> |


#### NodeStatus







_Appears in:_
- [QdrantClusterStatus](#qdrantclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name specifies the name of the node |  | Optional: \{\} <br /> |
| `started_at` _string_ | StartedAt specifies the time when the node started (in RFC3339 format) |  | Optional: \{\} <br /> |
| `state` _object (keys:[PodConditionType](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#podconditiontype-v1-core), values:[ConditionStatus](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#conditionstatus-v1-core))_ | States specifies the condition states of the node |  | Optional: \{\} <br /> |
| `version` _string_ | Version specifies the version of Qdrant running on the node |  | Optional: \{\} <br /> |
| `liveness` _boolean_ | Reports if qdrant node responded to liveness request (before readiness).<br />This is needed to beter report recovery process to the user. |  | Optional: \{\} <br /> |
| `zone` _string_ | The availibility zone the node is running in. |  | Optional: \{\} <br /> |
| `podPhase` _[PodPhase](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#podphase-v1-core)_ | Status phase of the Pod of the node |  | Optional: \{\} <br /> |
| `podConditions` _[PodCondition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#podcondition-v1-core) array_ | Conditions of the Pod of the node |  | Optional: \{\} <br /> |
| `podMessage` _string_ | Status message of the Pod of the node |  | Optional: \{\} <br /> |
| `podReason` _string_ | Status reason of the Pod of the node |  | Optional: \{\} <br /> |
| `containerStatuses` _[ContainerStatus](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#containerstatus-v1-core) array_ | Details container statuses of the Pod of the node |  | Optional: \{\} <br /> |
| `events` _[KubernetesEventInfo](#kuberneteseventinfo) array_ | Recent Kubernetes Events related to the Pod of the node<br />Events that happened in the last 30 minutes are stored. |  | Optional: \{\} <br /> |
| `restartCount` _integer_ | The number of times the main qdrant container has been restarted. |  | Optional: \{\} <br /> |
| `databasePVCStatus` _[NodePVCStatus](#nodepvcstatus)_ | Status of the database storage PVC |  | Optional: \{\} <br /> |
| `snapshotsPVCStatus` _[NodePVCStatus](#nodepvcstatus)_ | Status of the snapshots storage PVC |  | Optional: \{\} <br /> |
| `snapshotBackend` _[SnapshotBackend](#snapshotbackend)_ | SnapshotBackend is where the node stores Qdrant snapshots. |  | Enum: [volume object] <br />Optional: \{\} <br /> |
| `snapshotMigration` _[NodeSnapshotMigration](#nodesnapshotmigration)_ | SnapshotMigration reports the copy of the node's old snapshot volume into<br />object storage, or, after a rollback, the copy back to the snapshot volume.<br />It is set only where the operator runs that migration. |  | Optional: \{\} <br /> |


#### OnDemandReplicationType

_Underlying type:_ _string_

OnDemandReplicationType specifies the on-demand replication restart mode.

_Validation:_
- Enum: [Off Auto On]

_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description |
| --- | --- |
| `Off` |  |
| `Auto` |  |
| `On` |  |


#### Pause







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `owner` _string_ | Owner specifies the owner of the pause request. |  |  |
| `reason` _string_ | Reason specifies the reason for the pause request. |  |  |
| `creationTimestamp` _string_ | CreationTimestamp specifies the time when the pause request was created. |  |  |


#### PersistentVolumeClaimTemplate







_Appears in:_
- [Storage](#storage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[TemplateMetadata](#templatemetadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PersistentVolumeClaimSpec](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#persistentvolumeclaimspec-v1-core)_ | spec defines the desired characteristics of a volume requested by a pod author.<br />More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims |  | Optional: \{\} <br /> |


#### QdrantCloudRegion



QdrantCloudRegion is the Schema for the qdrantcloudregions API



_Appears in:_
- [QdrantCloudRegionList](#qdrantcloudregionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantCloudRegion` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantCloudRegionSpec](#qdrantcloudregionspec)_ |  |  |  |


#### QdrantCloudRegionList



QdrantCloudRegionList contains a list of QdrantCloudRegion





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantCloudRegionList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantCloudRegion](#qdrantcloudregion) array_ |  |  |  |


#### QdrantCloudRegionSpec



QdrantCloudRegionSpec defines the desired state of QdrantCloudRegion



_Appears in:_
- [QdrantCloudRegion](#qdrantcloudregion)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Id specifies the unique identifier of the region |  |  |
| `components` _[ComponentReference](#componentreference) array_ | Components specifies the list of components to be installed in the region |  | Optional: \{\} <br /> |
| `helmRepositories` _[HelmRepository](#helmrepository) array_ | HelmRepositories specifies the list of helm repositories to be created to the region<br />Deprecated: Use "Components" instead |  | Optional: \{\} <br /> |
| `helmReleases` _[HelmRelease](#helmrelease) array_ | HelmReleases specifies the list of helm releases to be created to the region<br />Deprecated: Use "Components" instead |  | Optional: \{\} <br /> |




#### QdrantCluster



QdrantCluster is the Schema for the qdrantclusters API



_Appears in:_
- [QdrantClusterList](#qdrantclusterlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantCluster` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantClusterSpec](#qdrantclusterspec)_ |  |  |  |


#### QdrantClusterList



QdrantClusterList contains a list of QdrantCluster





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantCluster](#qdrantcluster) array_ |  |  |  |


#### QdrantClusterRestore



QdrantClusterRestore is the Schema for the qdrantclusterrestores API



_Appears in:_
- [QdrantClusterRestoreList](#qdrantclusterrestorelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterRestore` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantClusterRestoreSpec](#qdrantclusterrestorespec)_ |  |  |  |


#### QdrantClusterRestoreList



QdrantClusterRestoreList contains a list of QdrantClusterRestore objects





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterRestoreList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantClusterRestore](#qdrantclusterrestore) array_ |  |  |  |


#### QdrantClusterRestoreSpec



QdrantClusterRestoreSpec defines the desired state of QdrantClusterRestore



_Appears in:_
- [QdrantClusterRestore](#qdrantclusterrestore)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `source` _[RestoreSource](#restoresource)_ | Source defines the source snapshot from which the restore will be done |  |  |
| `destination` _[RestoreDestination](#restoredestination)_ | Destination defines the destination cluster where the source data will end up |  |  |




#### QdrantClusterScheduledSnapshot



QdrantClusterScheduledSnapshot is the Schema for the qdrantclusterscheduledsnapshots API



_Appears in:_
- [QdrantClusterScheduledSnapshotList](#qdrantclusterscheduledsnapshotlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterScheduledSnapshot` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantClusterScheduledSnapshotSpec](#qdrantclusterscheduledsnapshotspec)_ |  |  |  |


#### QdrantClusterScheduledSnapshotList



QdrantClusterScheduledSnapshotList contains a list of QdrantCluster





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterScheduledSnapshotList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantClusterScheduledSnapshot](#qdrantclusterscheduledsnapshot) array_ |  |  |  |


#### QdrantClusterScheduledSnapshotSpec



QdrantClusterScheduledSnapshotSpec defines the desired state of QdrantCluster



_Appears in:_
- [QdrantClusterScheduledSnapshot](#qdrantclusterscheduledsnapshot)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cluster-id` _string_ | Id specifies the unique identifier of the cluster |  |  |
| `scheduleShortId` _string_ | Specifies short Id which identifies a schedule |  | MaxLength: 8 <br /> |
| `schedule` _string_ | Cron expression for frequency of creating snapshots, see https://en.wikipedia.org/wiki/Cron.<br />The schedule is specified in UTC. |  | Pattern: `^(@(annually\|yearly\|monthly\|weekly\|daily\|hourly\|reboot))\|(@every (\d+(ns\|us\|µs\|ms\|s\|m\|h))+)\|((((\d+,)+\d+\|([\d\*]+(\/\|-)\d+)\|\d+\|\*) ?)\{5,7\})$` <br /> |
| `retention` _string_ | Retention of schedule in hours |  | Pattern: `^[0-9]+h$` <br /> |




#### QdrantClusterSnapshot



QdrantClusterSnapshot is the Schema for the qdrantclustersnapshots API



_Appears in:_
- [QdrantClusterSnapshotList](#qdrantclustersnapshotlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterSnapshot` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantClusterSnapshotSpec](#qdrantclustersnapshotspec)_ |  |  |  |


#### QdrantClusterSnapshotList



QdrantClusterSnapshotList contains a list of QdrantClusterSnapshot





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantClusterSnapshotList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantClusterSnapshot](#qdrantclustersnapshot) array_ |  |  |  |


#### QdrantClusterSnapshotPhase

_Underlying type:_ _string_





_Appears in:_
- [QdrantClusterSnapshotStatus](#qdrantclustersnapshotstatus)

| Field | Description |
| --- | --- |
| `Running` |  |
| `Skipped` |  |
| `Failed` |  |
| `Succeeded` |  |


#### QdrantClusterSnapshotSpec







_Appears in:_
- [QdrantClusterSnapshot](#qdrantclustersnapshot)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cluster-id` _string_ | The cluster ID for which a Snapshot need to be taken<br />The cluster should be in the same namespace as this QdrantClusterSnapshot is located |  |  |
| `creation-timestamp` _integer_ | The CreationTimestamp of the backup (expressed in Unix epoch format) |  | Optional: \{\} <br /> |
| `scheduleShortId` _string_ | Specifies the short Id which identifies a schedule, if any.<br />This field should not be set if the backup is made manually. |  | MaxLength: 8 <br />Optional: \{\} <br /> |
| `retention` _string_ | The retention period of this snapshot in hours, if any.<br />If not set, the backup doesn't have a retention period, meaning it will not be removed. |  | Pattern: `^[0-9]+h$` <br />Optional: \{\} <br /> |




#### QdrantClusterSpec



QdrantClusterSpec defines the desired state of QdrantCluster



_Appears in:_
- [QdrantCluster](#qdrantcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Id specifies the unique identifier of the cluster |  |  |
| `version` _string_ | Version specifies the version of Qdrant to deploy |  |  |
| `size` _integer_ | Size specifies the desired number of Qdrant nodes in the cluster |  | Maximum: 100 <br />Minimum: 1 <br /> |
| `servicePerNode` _boolean_ | ServicePerNode specifies whether the cluster should start a dedicated service for each node. | true | Optional: \{\} <br /> |
| `clusterManager` _boolean_ | ClusterManager specifies whether to use the cluster manager for this cluster.<br />The Python-operator will deploy a dedicated cluster manager instance.<br />The Go-operator will use a shared instance.<br />If not set, the default will be taken from the operator config. |  | Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend specifies whether to suspend the cluster.<br />If enabled, the cluster will be suspended and all related resources will be removed except the PVCs. | false | Optional: \{\} <br /> |
| `pauses` _[Pause](#pause) array_ | Pauses specifies a list of pause request by developer for manual maintenance.<br />Operator will skip handling any changes in the CR if any pause request is present. |  | Optional: \{\} <br /> |
| `image` _[QdrantImage](#qdrantimage)_ | Image specifies the image to use for each Qdrant node. |  | Optional: \{\} <br /> |
| `resources` _[Resources](#resources)_ | Resources specifies the resources to allocate for each Qdrant node. |  |  |
| `security` _[QdrantSecurityContext](#qdrantsecuritycontext)_ | Security specifies the security context for each Qdrant node. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#toleration-v1-core) array_ | Tolerations specifies the tolerations for each Qdrant node. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector specifies the node selector for each Qdrant node. |  | Optional: \{\} <br /> |
| `config` _[QdrantConfiguration](#qdrantconfiguration)_ | Config specifies the Qdrant configuration setttings for the clusters. |  | Optional: \{\} <br /> |
| `ingress` _[Ingress](#ingress)_ | Ingress specifies the ingress for the cluster. |  | Optional: \{\} <br /> |
| `routing` _[RoutingSpec](#routingspec)_ | Routing specifies per-cluster overrides for how traffic reaches this<br />cluster. Each field falls back to the operator's region-wide default<br />when it is not set. |  | Optional: \{\} <br /> |
| `service` _[KubernetesService](#kubernetesservice)_ | Service specifies the configuration of the Qdrant Kubernetes Service. |  | Optional: \{\} <br /> |
| `gpu` _[GPU](#gpu)_ | GPU specifies GPU configuration for the cluster. If this field is not set, no GPU will be used. |  | Optional: \{\} <br /> |
| `statefulSet` _[KubernetesStatefulSet](#kubernetesstatefulset)_ | StatefulSet specifies the configuration of the Qdrant Kubernetes StatefulSet. |  | Optional: \{\} <br /> |
| `storageClassNames` _[StorageClassNames](#storageclassnames)_ | StorageClassNames specifies the storage class names for db and snapshots. |  | Optional: \{\} <br /> |
| `storage` _[Storage](#storage)_ | Storage specifies the storage specification for the PVCs of the cluster. If the field is not set, no configuration will be applied. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#topologyspreadconstraint-v1-core)_ | TopologySpreadConstraints specifies the topology spread constraints for the cluster. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#poddisruptionbudgetspec-v1-policy)_ | PodDisruptionBudget specifies the pod disruption budget for the cluster. |  | Optional: \{\} <br /> |
| `restartAllPodsConcurrently` _boolean_ | RestartAllPodsConcurrently specifies whether to restart all pods concurrently (also called one-shot-restart).<br />If enabled, all the pods in the cluster will be restarted concurrently in situations where multiple pods<br />need to be restarted, like when RestartedAtAnnotationKey is added/updated or the Qdrant version needs to be upgraded.<br />This helps sharded but not replicated clusters to reduce downtime to a possible minimum during restart.<br />If unset, the operator is going to restart nodes concurrently if none of the collections if replicated. |  | Optional: \{\} <br /> |
| `onDemandReplication` _[OnDemandReplicationType](#ondemandreplicationtype)_ | OnDemandReplication specifies the on-demand replication restart mode.<br />Off (default): Normal restart behavior. Pods are restarted directly.<br />Auto: The operator checks telemetry for non-replicated shards. If found, uses the recreate-node flow.<br />On: Always uses the recreate-node flow for eligible restart triggers. | Off | Enum: [Off Auto On] <br />Optional: \{\} <br /> |
| `startupDelaySeconds` _integer_ | If StartupDelaySeconds is set (> 0), an additional 'sleep <value>' will be emitted to the pod startup.<br />The sleep will be added when a pod is restarted, it will not force any pod to restart.<br />This feature can be used for debugging the core, e.g. if a pod is in crash loop, it provided a way<br />to inspect the attached storage. |  | Optional: \{\} <br /> |
| `rebalanceStrategy` _[RebalanceStrategy](#rebalancestrategy)_ | RebalanceStrategy specifies the strategy to use for automaticially rebalancing shards the cluster.<br />Cluster-manager needs to be enabled for this feature to work. |  | Enum: [by_count by_size by_count_and_size disabled] <br />Optional: \{\} <br /> |
| `readClusters` _[ReadCluster](#readcluster) array_ | ReadClusters specifies the read clusters for this cluster to synchronize.<br />Cluster-manager needs to be enabled for this feature to work. |  | Optional: \{\} <br /> |
| `writeCluster` _[WriteCluster](#writecluster)_ | WriteCluster specifies the write cluster for this cluster. This configures the NetworkPolicy to allow egress to the write cluster. |  | Optional: \{\} <br /> |
| `multiAZ` _boolean_ | MultiAZ indicates that this cluster spans multiple availability zones<br />and traffic should be kept same-zone where possible. When true, the<br />operator propagates the flag to the generated QdrantClusterRouting so<br />the route-manager enables zone-aware load balancing on the Envoy<br />clusters that front this Qdrant cluster. | false | Optional: \{\} <br /> |




#### QdrantConfiguration







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `collection` _[QdrantConfigurationCollection](#qdrantconfigurationcollection)_ | Collection specifies the default collection configuration for Qdrant. |  | Optional: \{\} <br /> |
| `log_level` _string_ | LogLevel specifies the log level for Qdrant. |  | Optional: \{\} <br /> |
| `service` _[QdrantConfigurationService](#qdrantconfigurationservice)_ | Service specifies the service level configuration for Qdrant. |  | Optional: \{\} <br /> |
| `tls` _[QdrantConfigurationTLS](#qdrantconfigurationtls)_ | TLS specifies the TLS configuration for Qdrant. |  | Optional: \{\} <br /> |
| `storage` _[StorageConfig](#storageconfig)_ | Storage specifies the storage configuration for Qdrant. |  | Optional: \{\} <br /> |
| `inference` _[InferenceConfig](#inferenceconfig)_ | Inference configuration. This is used in Qdrant Managed Cloud only. If not set Inference is not available to this cluster. |  | Optional: \{\} <br /> |
| `shared_indexing` _[SharedIndexingConfig](#sharedindexingconfig)_ | SharedIndexing overrides the region default for shared indexing on this cluster.<br />This is used in Qdrant Managed Cloud only. If not set, the region default from the<br />operator settings applies. |  | Optional: \{\} <br /> |
| `audit` _[AuditConfig](#auditconfig)_ | Audit specifies the audit logging configuration for Qdrant. |  | Optional: \{\} <br /> |


#### QdrantConfigurationCollection







_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `replication_factor` _integer_ | ReplicationFactor specifies the default number of replicas of each shard |  | Optional: \{\} <br /> |
| `write_consistency_factor` _integer_ | WriteConsistencyFactor specifies how many replicas should apply the operation to consider it successful |  | Optional: \{\} <br /> |
| `vectors` _[QdrantConfigurationCollectionVectors](#qdrantconfigurationcollectionvectors)_ | Vectors specifies the default parameters for vectors |  | Optional: \{\} <br /> |
| `strict_mode` _[QdrantConfigurationCollectionStrictMode](#qdrantconfigurationcollectionstrictmode)_ | StrictMode specifies the strict mode configuration for the collection |  | Optional: \{\} <br /> |


#### QdrantConfigurationCollectionStrictMode







_Appears in:_
- [QdrantConfigurationCollection](#qdrantconfigurationcollection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `max_payload_index_count` _integer_ | MaxPayloadIndexCount represents the maximal number of payload indexes allowed to be created.<br />It can be set for Qdrant version >= 1.16.0<br />Default to 100 if omitted and Qdrant version >= 1.16.0 |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### QdrantConfigurationCollectionVectors







_Appears in:_
- [QdrantConfigurationCollection](#qdrantconfigurationcollection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `on_disk` _boolean_ | OnDisk specifies whether vectors should be stored in memory or on disk. |  | Optional: \{\} <br /> |


#### QdrantConfigurationService







_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `api_key` _[QdrantSecretKeyRef](#qdrantsecretkeyref)_ | ApiKey for the qdrant instance |  | Optional: \{\} <br /> |
| `read_only_api_key` _[QdrantSecretKeyRef](#qdrantsecretkeyref)_ | ReadOnlyApiKey for the qdrant instance |  | Optional: \{\} <br /> |
| `jwt_rbac` _boolean_ | JwtRbac specifies whether to enable jwt rbac for the qdrant instance<br />Default is false |  | Optional: \{\} <br /> |
| `hide_jwt_dashboard` _boolean_ | HideJwtDashboard specifies whether to hide the JWT dashboard of the embedded UI<br />Default is false |  | Optional: \{\} <br /> |
| `enable_tls` _boolean_ | EnableTLS specifies whether to enable tls for the qdrant instance<br />Default is false |  | Optional: \{\} <br /> |
| `max_request_size_mb` _integer_ | MaxRequestSizeMb specifies them maximum size of POST data in a single request in megabytes<br />Default, if not set is 32 (MB) |  | Optional: \{\} <br /> |


#### QdrantConfigurationTLS







_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cert` _[QdrantSecretKeyRef](#qdrantsecretkeyref)_ | Reference to the secret containing the server certificate chain file |  | Optional: \{\} <br /> |
| `key` _[QdrantSecretKeyRef](#qdrantsecretkeyref)_ | Reference to the secret containing the server private key file |  | Optional: \{\} <br /> |
| `caCert` _[QdrantSecretKeyRef](#qdrantsecretkeyref)_ | Reference to the secret containing the CA certificate file |  | Optional: \{\} <br /> |


#### QdrantEntity



QdrantEntity is the Schema for the qdrantentities API



_Appears in:_
- [QdrantEntityList](#qdrantentitylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantEntity` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantEntitySpec](#qdrantentityspec)_ |  |  |  |


#### QdrantEntityList



QdrantEntityList contains a list of QdrantEntity objects





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantEntityList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantEntity](#qdrantentity) array_ |  |  |  |


#### QdrantEntitySpec



QdrantEntitySpec defines the desired state of QdrantEntity



_Appears in:_
- [QdrantEntity](#qdrantentity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The unique identifier of the entity (in UUID format). |  |  |
| `entityType` _string_ | The type of the entity. |  |  |
| `clusterId` _string_ | The optional cluster identifier |  | Optional: \{\} <br /> |
| `createdAt` _[MicroTime](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#microtime-v1-meta)_ | Timestamp when the entity was created. |  |  |
| `lastUpdatedAt` _[MicroTime](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#microtime-v1-meta)_ | Timestamp when the entity was last updated. |  |  |
| `deletedAt` _[MicroTime](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#microtime-v1-meta)_ | Timestamp when the entity was deleted (or is started to be deleting).<br />If not set the entity is not deleted |  |  |
| `payload` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#json-v1-apiextensions-k8s-io)_ | Generic payload for this entity |  |  |




#### QdrantEntityStatusResult



QdrantEntityStatusResult is the last result from the invocation to a manager



_Appears in:_
- [QdrantEntityStatus](#qdrantentitystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `result` _[EntityResult](#entityresult)_ | The result of last reconcile of the entity |  | Enum: [Ok Pending Error] <br /> |
| `reason` _string_ | The reason of the result (e.g. in case of an error) |  |  |
| `payload` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#json-v1-apiextensions-k8s-io)_ | The optional payload of the status. |  |  |


#### QdrantImage







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `repository` _string_ | Repository specifies the repository of the Qdrant image.<br />If not specified defaults the config of the operator (or qdrant/qdrant if not specified in operator). |  | Optional: \{\} <br /> |
| `pullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#pullpolicy-v1-core)_ | PullPolicy specifies the image pull policy for the Qdrant image.<br />If not specified defaults the config of the operator (or IfNotPresent if not specified in operator). |  | Optional: \{\} <br /> |
| `pullSecretName` _string_ | PullSecretName specifies the pull secret for the Qdrant image. |  | Optional: \{\} <br /> |


#### QdrantNodePoolDefault



QdrantNodePoolDefault is a singleton (named "default") selecting the node pool version new workloads are scheduled onto.



_Appears in:_
- [QdrantNodePoolDefaultList](#qdrantnodepooldefaultlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantNodePoolDefault` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantNodePoolDefaultSpec](#qdrantnodepooldefaultspec)_ |  |  | Required: \{\} <br /> |


#### QdrantNodePoolDefaultList



QdrantNodePoolDefaultList contains a list of QdrantNodePoolDefault





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantNodePoolDefaultList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantNodePoolDefault](#qdrantnodepooldefault) array_ |  |  |  |


#### QdrantNodePoolDefaultSpec



QdrantNodePoolDefaultSpec defines the desired state of QdrantNodePoolDefault.



_Appears in:_
- [QdrantNodePoolDefault](#qdrantnodepooldefault)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Node pool version that new and recreated workloads target. Not checked against the QdrantNodePoolVersion CRs yet. |  | Pattern: `^v[0-9]+\.[0-9]+\.[0-9]+$` <br /> |




#### QdrantNodePoolVersion



QdrantNodePoolVersion describes a versioned node pool (qdrant.io/node-pool-version) available in the region.



_Appears in:_
- [QdrantNodePoolVersionList](#qdrantnodepoolversionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantNodePoolVersion` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantNodePoolVersionSpec](#qdrantnodepoolversionspec)_ |  |  | Required: \{\} <br /> |


#### QdrantNodePoolVersionList



QdrantNodePoolVersionList contains a list of QdrantNodePoolVersion





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantNodePoolVersionList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantNodePoolVersion](#qdrantnodepoolversion) array_ |  |  |  |


#### QdrantNodePoolVersionSpec



QdrantNodePoolVersionSpec defines the desired state of QdrantNodePoolVersion.



_Appears in:_
- [QdrantNodePoolVersion](#qdrantnodepoolversion)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Node pool version, matching the qdrant.io/node-pool-version label and taint on the nodes. |  | Pattern: `^v[0-9]+\.[0-9]+\.[0-9]+$` <br /> |
| `kubernetesVersion` _string_ | Kubernetes version the node pool runs. |  | Pattern: `^[0-9]+\.[0-9]+(\.[0-9]+)?$` <br /> |
| `available` _boolean_ | Whether new workloads may be scheduled onto this node pool version. |  |  |
| `endOfLife` _[NodePoolEndOfLife](#nodepoolendoflife)_ | Absent means no retirement is known yet. |  | Optional: \{\} <br /> |




#### QdrantRelease



QdrantRelease describes an available Qdrant release



_Appears in:_
- [QdrantReleaseList](#qdrantreleaselist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantRelease` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[QdrantReleaseSpec](#qdrantreleasespec)_ |  |  |  |


#### QdrantReleaseList



QdrantReleaseList contains a list of QdrantRelease





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `qdrant.io/v1` | | |
| `kind` _string_ | `QdrantReleaseList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[QdrantRelease](#qdrantrelease) array_ |  |  |  |


#### QdrantReleaseSpec



QdrantReleaseSpec defines the desired state of QdrantRelease



_Appears in:_
- [QdrantRelease](#qdrantrelease)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version number (should be semver compliant).<br />E.g. "v1.10.1" |  |  |
| `default` _boolean_ | If set, this version is default for new clusters on Cloud.<br />There should be only 1 Qdrant version in the platform set as default. | false | Optional: \{\} <br /> |
| `image` _string_ | Full docker image to use for this version.<br />If empty, a default image will be derived from Version (and qdrant/qdrant is assumed). |  | Optional: \{\} <br /> |
| `unavailable` _boolean_ | If set, this version cannot be used for new clusters. | false | Optional: \{\} <br /> |
| `endOfLife` _boolean_ | If set, this version is no longer actively supported. | false | Optional: \{\} <br /> |
| `accountIds` _string array_ | If set, this version can only be used by accounts with given IDs. |  | Optional: \{\} <br /> |
| `accountPrivileges` _string array_ | If set, this version can only be used by accounts that have been given the listed privileges. |  | Optional: \{\} <br /> |
| `remarks` _string_ | General remarks for human reading |  | Optional: \{\} <br /> |
| `releaseNotesURL` _string_ | Release Notes URL for the specified version |  |  |


#### QdrantSecretKeyRef







_Appears in:_
- [QdrantConfigurationService](#qdrantconfigurationservice)
- [QdrantConfigurationTLS](#qdrantconfigurationtls)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretKeyRef` _[SecretKeySelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#secretkeyselector-v1-core)_ | SecretKeyRef to the secret containing data to configure the qdrant instance |  | Optional: \{\} <br /> |


#### QdrantSecurityContext







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `user` _integer_ | User specifies the user to run the Qdrant process as. |  |  |
| `group` _integer_ | Group specifies the group to run the Qdrant process as. |  |  |
| `fsGroup` _integer_ | FsGroup specifies file system group to run the Qdrant process as. |  | Optional: \{\} <br /> |


#### ReadCluster







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Id specifies the unique identifier of the read cluster |  |  |


#### RebalanceStrategy

_Underlying type:_ _string_

RebalanceStrategy specifies the strategy to use for automatically rebalancing shards the cluster.

_Validation:_
- Enum: [by_count by_size by_count_and_size disabled]

_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description |
| --- | --- |
| `by_count` |  |
| `by_size` |  |
| `by_count_and_size` |  |
| `disabled` |  |


#### RegionCapabilities







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `volumeSnapshot` _boolean_ | VolumeSnapshot specifies whether the Kubernetes cluster supports volume snapshot |  | Optional: \{\} <br /> |
| `volumeExpansion` _boolean_ | VolumeExpansion specifies whether the Kubernetes cluster supports volume expansion |  | Optional: \{\} <br /> |


#### RegionPhase

_Underlying type:_ _string_





_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description |
| --- | --- |
| `Ready` |  |
| `NotReady` |  |
| `FailedToSync` |  |


#### ResourceRequests







_Appears in:_
- [Resources](#resources)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cpu` _string_ | CPU specifies the CPU request for each Qdrant node. |  | Optional: \{\} <br /> |
| `memory` _string_ | Memory specifies the memory request for each Qdrant node. |  | Optional: \{\} <br /> |


#### Resources







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cpu` _string_ | CPU specifies the CPU limit for each Qdrant node. |  |  |
| `memory` _string_ | Memory specifies the memory limit for each Qdrant node. |  |  |
| `storage` _string_ | Storage specifies the storage amount for each Qdrant node. |  |  |
| `requests` _[ResourceRequests](#resourcerequests)_ | Requests specifies the resource requests for each Qdrant node. |  | Optional: \{\} <br /> |


#### RestoreDestination







_Appears in:_
- [QdrantClusterRestoreSpec](#qdrantclusterrestorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the destination cluster |  |  |
| `namespace` _string_ | Namespace of the destination cluster |  |  |
| `create` _boolean_ | Create when set to true indicates that<br />a new cluster with the specified name should be created.<br />Otherwise, if set to false, the existing cluster is going to be restored<br />to the specified state. |  | Optional: \{\} <br /> |


#### RestorePhase

_Underlying type:_ _string_





_Appears in:_
- [QdrantClusterRestoreStatus](#qdrantclusterrestorestatus)

| Field | Description |
| --- | --- |
| `Running` |  |
| `Skipped` |  |
| `Failed` |  |
| `Succeeded` |  |
| `Pending` |  |


#### RestoreSource







_Appears in:_
- [QdrantClusterRestoreSpec](#qdrantclusterrestorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `snapshotName` _string_ | SnapshotName is the name of the snapshot from which we wish to restore |  |  |
| `namespace` _string_ | Namespace of the snapshot |  |  |


#### RoutingSpec



RoutingSpec holds per-cluster routing overrides.

Every field is three-state: nil means "use the default the operator supplies",
true and false override it in either direction. Each getter takes that default
as an argument, so a field can be backed by region-wide config without any
change here — EnableAccessLog already is, and Shared/Dedicated can be later.

The operator must resolve every field to a concrete value before it reaches
QdrantClusterRouting: the routing data plane reads those with
refs.DerefPointer, so a nil Shared arrives as false, which means "exclude from
shared routing" rather than "unset".



_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableAccessLog` _boolean_ | EnableAccessLog enables the (proxy) access log for this cluster.<br />If unset, the region-wide operator config default applies. |  | Optional: \{\} <br /> |
| `shared` _boolean_ | Shared indicates the cluster uses (at least one) shared loadbalancer.<br />If unset, the operator default applies, which is currently true for every<br />region. |  | Optional: \{\} <br /> |
| `dedicated` _boolean_ | Dedicated indicates the cluster uses (at least one) dedicated loadbalancer.<br />If unset, the operator default applies, which is currently false for every<br />region. |  | Optional: \{\} <br /> |


#### ScheduledSnapshotPhase

_Underlying type:_ _string_





_Appears in:_
- [QdrantClusterScheduledSnapshotStatus](#qdrantclusterscheduledsnapshotstatus)

| Field | Description |
| --- | --- |
| `Active` |  |
| `Disabled` |  |


#### SharedIndexingConfig



SharedIndexingConfig specifies the per-cluster shared indexing override.



_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether shared indexing is enabled for the cluster.<br />If unset, the region default from the operator settings applies.<br />If true, the cluster opts in; if false, the cluster opts out.<br />Even when enabled, the operator turns shared indexing on only for supported<br />Qdrant versions and when the cluster can run it. |  | Optional: \{\} <br /> |


#### SnapshotBackend

_Underlying type:_ _string_

SnapshotBackend is where a node stores Qdrant snapshots.

_Validation:_
- Enum: [volume object]

_Appears in:_
- [NodeStatus](#nodestatus)

| Field | Description |
| --- | --- |
| `volume` | SnapshotBackendVolume stores snapshots on the node's snapshot volume.<br /> |
| `object` | SnapshotBackendObject stores snapshots in object storage.<br /> |


#### SnapshotMigrationState

_Underlying type:_ _string_

SnapshotMigrationState is the state of a node's snapshot migration.

_Validation:_
- Enum: [pending migrated pvcDeleted restoring]

_Appears in:_
- [NodeSnapshotMigration](#nodesnapshotmigration)

| Field | Description |
| --- | --- |
| `pending` | SnapshotMigrationPending means the old snapshot volume is not fully copied yet.<br /> |
| `migrated` | SnapshotMigrationMigrated means every snapshot is copied and verified.<br /> |
| `pvcDeleted` | SnapshotMigrationPVCDeleted means the old snapshot PVC is deleted.<br /> |
| `restoring` | SnapshotMigrationRestoring means the node left object storage, and the<br />snapshots in object storage are not fully copied back to its snapshot volume yet.<br /> |


#### SnapshotsConfig



SnapshotsConfig selects exactly one object storage backend for Qdrant snapshots.



_Appears in:_
- [StorageConfig](#storageconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `s3` _[SnapshotsS3Config](#snapshotss3config)_ | S3 stores snapshots in Amazon S3 or an S3-compatible store. |  | Optional: \{\} <br /> |




#### SnapshotsS3Config



SnapshotsS3Config holds the S3 settings for Qdrant snapshot storage.



_Appears in:_
- [SnapshotsConfig](#snapshotsconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bucket` _string_ | Bucket is the name of the bucket that stores the snapshots. |  | MinLength: 1 <br /> |
| `region` _string_ | Region is the region of the bucket. |  | Optional: \{\} <br /> |
| `endpoint_url` _string_ | EndpointURL is the URL of the S3 API. Set it for an S3-compatible store or a proxy. |  | Optional: \{\} <br /> |
| `prefix` _string_ | Prefix is the key prefix under which Qdrant stores snapshots in the bucket.<br />Requires Qdrant v1.19.2 or later. |  | Optional: \{\} <br /> |
| `timeout_sec` _integer_ | TimeoutSec is the timeout of one request, body included, in seconds.<br />Qdrant uses 30 seconds when it is unset.<br />Requires Qdrant v1.20.0 or later. Older versions do not get it. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `connect_timeout_sec` _integer_ | ConnectTimeoutSec is the timeout to open a connection, in seconds.<br />Requires Qdrant v1.20.0 or later. Older versions do not get it. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `max_retries` _integer_ | MaxRetries is how many times Qdrant retries a failed request. A download<br />that outlives the request timeout resumes on each retry. 0 disables retries.<br />Requires Qdrant v1.20.0 or later. Older versions do not get it. |  | Optional: \{\} <br /> |
| `retry_timeout_sec` _integer_ | RetryTimeoutSec is how long Qdrant keeps retrying after the first attempt,<br />in seconds.<br />Requires Qdrant v1.20.0 or later. Older versions do not get it. |  | Optional: \{\} <br /> |
| `credentials` _[SnapshotsS3Credentials](#snapshotss3credentials)_ | Credentials selects how Qdrant authenticates to the store. Without it, Qdrant<br />uses the pod's own cloud identity. |  | Optional: \{\} <br /> |


#### SnapshotsS3Credentials

_Underlying type:_ _[struct{SecretRef *SnapshotsS3SecretRef "json:\"secretRef,omitempty\""; ContainerCredentials *SnapshotsContainerCredentials "json:\"containerCredentials,omitempty\""}](#struct{secretref-*snapshotss3secretref-"json:\"secretref,omitempty\"";-containercredentials-*snapshotscontainercredentials-"json:\"containercredentials,omitempty\""})_

SnapshotsS3Credentials holds at most one way to authenticate to the store.
It holds references to Secrets only, never credential values.



_Appears in:_
- [SnapshotsS3Config](#snapshotss3config)





#### Storage







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `volumeAttributesClassName` _string_ | VolumeAttributesClassName specifies VolumeAttributeClass name to use for the storage PVCs |  | Optional: \{\} <br /> |
| `volumeSnapshotClassName` _string_ | VolumeSnapshotClassName specifies the VolumeSnapshotClass used when creating<br />VolumeSnapshot resources for this cluster's backups. |  | Optional: \{\} <br /> |
| `iops` _integer_ | IOPS defines the IOPS number to configure for the storage PVCs |  | Optional: \{\} <br /> |
| `throughput` _integer_ | Throughput defines the throughput number in MB/s for the storage PVCs |  | Optional: \{\} <br /> |
| `additionalVolumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#volume-v1-core) array_ | AdditionalVolumes specifies additional volumes to add to the Qdrant Pods. |  | Optional: \{\} <br /> |
| `additionalVolumeClaimTemplates` _[PersistentVolumeClaimTemplate](#persistentvolumeclaimtemplate) array_ | AdditionalVolumeClaimTemplates specifies volumeClaimTemplates to create for each Qdrant Pod.<br />These are added in addition to the default storage and snapshot PVCs created by the operator. |  | Optional: \{\} <br /> |
| `additionalVolumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#volumemount-v1-core) array_ | AdditionalVolumeMounts specifies additional volumeMounts to add to the Qdrant container. |  | Optional: \{\} <br /> |


#### StorageClass







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name specifies the name of the storage class |  |  |
| `default` _boolean_ | Default specifies whether the storage class is the default storage class |  |  |
| `provisioner` _string_ | Provisioner specifies the provisioner of the storage class |  |  |
| `allowVolumeExpansion` _boolean_ | AllowVolumeExpansion specifies whether the storage class allows volume expansion |  |  |
| `reclaimPolicy` _string_ | ReclaimPolicy specifies the reclaim policy of the storage class |  |  |
| `parameters` _object (keys:string, values:string)_ | Parameters specifies the parameters of the storage class |  | Optional: \{\} <br /> |


#### StorageClassNames







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `db` _string_ | DB specifies the storage class name for db volume. |  | Optional: \{\} <br /> |
| `snapshots` _string_ | Snapshots specifies the storage class name for snapshots volume. |  | Optional: \{\} <br /> |


#### StorageConfig







_Appears in:_
- [QdrantConfiguration](#qdrantconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `performance` _[StoragePerformanceConfig](#storageperformanceconfig)_ | Performance configuration |  | Optional: \{\} <br /> |
| `maxCollections` _integer_ | MaxCollections represents the maximal number of collections allowed to be created.<br />It can be set for Qdrant version >= 1.14.1<br />Default to 1000 if omitted and Qdrant version >= 1.15.0 |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `snapshots` _[SnapshotsConfig](#snapshotsconfig)_ | Snapshots stores Qdrant snapshots in object storage instead of on the<br />per-node snapshot volume. Without it, the operator keeps the snapshot volume.<br />Setting it moves only new snapshots. The operator copies snapshots that are<br />already on the snapshot volume only when its snapshot migration setting is on.<br />The operator renders it as Qdrant's storage.snapshots_config.<br />Requires Qdrant v1.16.0 or later. |  | Optional: \{\} <br /> |


#### StoragePerformanceConfig







_Appears in:_
- [StorageConfig](#storageconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `optimizer_cpu_budget` _integer_ | OptimizerCPUBudget defines the number of CPU allocation.<br />If 0 - auto selection, keep 1 or more CPUs unallocated depending on CPU size<br />If negative - subtract this number of CPUs from the available CPUs.<br />If positive - use this exact number of CPUs. |  | Optional: \{\} <br /> |
| `async_scorer` _boolean_ | AsyncScorer enables io_uring when rescoring |  | Optional: \{\} <br /> |
| `io_uring` _[IOUringMode](#iouringmode)_ | IOUring selects the async I/O mode, supported from Qdrant v1.19.0.<br />When set it overrides AsyncScorer. |  | Enum: [auto disabled] <br />Optional: \{\} <br /> |


#### TemplateMetadata







_Appears in:_
- [PersistentVolumeClaimTemplate](#persistentvolumeclaimtemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name must be unique within a namespace. Is required when creating resources, although<br />some resources may allow a client to request the generation of an appropriate name<br />automatically. Name is primarily intended for creation idempotence and configuration<br />definition.<br />Cannot be updated.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:string)_ | Map of string keys and values that can be used to organize and categorize<br />(scope and select) objects. May match selectors of replication controllers<br />and services.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations is an unstructured key value map stored with a resource that may be<br />set by external tools to store and retrieve arbitrary metadata. They are not<br />queryable and should be preserved when modifying objects.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations |  | Optional: \{\} <br /> |


#### TraefikConfig







_Appears in:_
- [Ingress](#ingress)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowedSourceRanges` _string array_ | AllowedSourceRanges specifies the allowed CIDR source ranges for the ingress. |  | Optional: \{\} <br /> |
| `entryPoints` _string array_ | EntryPoints is the list of traefik entry points to use for the ingress route.<br />If nothing is set, it will take the entryPoints configured in the operator config. |  |  |


#### VolumeAttributesClass







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name specifies the name of the volume atrribute class |  |  |
| `driver` _string_ | Driver specifies the driver of the volume atrribute class |  |  |
| `parameters` _object (keys:string, values:string)_ | Parameters specifies the parameters of the volume atrribute class |  | Optional: \{\} <br /> |


#### VolumeSnapshotClass







_Appears in:_
- [QdrantCloudRegionStatus](#qdrantcloudregionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name specifies the name of the volume snapshot class |  |  |
| `driver` _string_ | Driver specifies the driver of the volume snapshot class |  |  |


#### VolumeSnapshotInfo







_Appears in:_
- [QdrantClusterSnapshotStatus](#qdrantclustersnapshotstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `volumeSnapshotName` _string_ | VolumeSnapshotName is the name of the volume snapshot |  |  |
| `volumeName` _string_ | VolumeName is the name of the volume that was backed up |  |  |
| `readyToUse` _boolean_ | ReadyToUse indicates if the volume snapshot is ready to use |  | Optional: \{\} <br /> |
| `snapshotHandle` _string_ | SnapshotHandle is the identifier of the volume snapshot in the respective cloud provider |  | Optional: \{\} <br /> |
| `error` _[VolumeSnapshotError](#volumesnapshoterror)_ | Error contains the error details if the snapshot creation failed |  | Optional: \{\} <br /> |
| `events` _[KubernetesEventInfo](#kuberneteseventinfo) array_ | Recent Kubernetes Events related to the VolumeSnapshot<br />Events that happened in the last 30 minutes are stored. |  | Optional: \{\} <br /> |


#### WriteCluster







_Appears in:_
- [QdrantClusterSpec](#qdrantclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Id specifies the unique identifier of the write cluster |  |  |



## routing.qdrant.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the routing.qdrant.io v1alpha1 API group

### Resource Types
- [EnvoyBootstrapConfig](#envoybootstrapconfig)
- [QdrantClusterRouting](#qdrantclusterrouting)



#### BootstrapStatusInfo



BootstrapStatusInfo is part of QdrantClusterRoutingStatus.



_Appears in:_
- [QdrantClusterRoutingStatus](#qdrantclusterroutingstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `routeId` _string_ | Identifier of the route this bootstrap status info belongs to. |  |  |
| `shared` _boolean_ | Set if the route uses a shared loadbalancer. |  |  |
| `dedicated` _boolean_ | Set if the route uses a dedicated loadbalancer. |  |  |
| `bootstrapped` _boolean_ | Set to true if routing of the Qdrant cluster has been bootstrapped once for this specific route. |  |  |


#### EnvoyBootstrapConfig



EnvoyBootstrapConfig is the Schema for the envoybootstrapconfigs API.
It declares the desired state for an Envoy bootstrap configuration.
The route-manager reconciler watches these resources and produces a
ConfigMap (rendered bootstrap JSON) and a Secret (access token) in the
same namespace.



_Appears in:_
- [EnvoyBootstrapConfigList](#envoybootstrapconfiglist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `routing.qdrant.io/v1alpha1` | | |
| `kind` _string_ | `EnvoyBootstrapConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[EnvoyBootstrapConfigSpec](#envoybootstrapconfigspec)_ |  |  |  |




#### EnvoyBootstrapConfigSpec



EnvoyBootstrapConfigSpec describes the desired Envoy bootstrap configuration.



_Appears in:_
- [EnvoyBootstrapConfig](#envoybootstrapconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterID` _string_ | ClusterID identifies the Qdrant cluster this Envoy instance serves.<br />When set the Envoy runs in dedicated mode for this cluster.<br />When nil it runs in shared mode. |  | Optional: \{\} <br /> |
| `proxyProtocolEnabled` _boolean_ | ProxyProtocolEnabled enables the PROXY protocol on Envoy listeners. | false | Optional: \{\} <br /> |
| `multiAZ` _boolean_ | MultiAZ marks this Envoy fleet as the multi-AZ load balancer. When true,<br />the route-manager advertises this fact to Envoy via node metadata so that<br />zone-aware routing decisions can be made per-cluster via<br />QdrantClusterRouting.spec.multiAZ. | false | Optional: \{\} <br /> |
| `loadBalancerService` _[LoadBalancerServiceReference](#loadbalancerservicereference)_ | LoadBalancerService identifies the Kubernetes Service backing this Envoy<br />fleet's cloud load balancer. |  | Optional: \{\} <br /> |




#### LoadBalancerServiceReference



LoadBalancerServiceReference identifies a Kubernetes Service that exposes an
Envoy fleet through a cloud load balancer.



_Appears in:_
- [EnvoyBootstrapConfigSpec](#envoybootstrapconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the Service name. |  |  |
| `namespace` _string_ | Namespace is the Service namespace.<br />If empty, defaults to the namespace where the EnvoyBootstrapConfig is created. |  | Optional: \{\} <br /> |


#### QdrantClusterRouting



QdrantClusterRouting is the Schema for the routing towards Qdrant clusters API



_Appears in:_
- [QdrantClusterRoutingList](#qdrantclusterroutinglist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `routing.qdrant.io/v1alpha1` | | |
| `kind` _string_ | `QdrantClusterRouting` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.28/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[QdrantClusterRoutingSpec](#qdrantclusterroutingspec)_ |  |  |  |




#### QdrantClusterRoutingSpec



QdrantClusterRoutingSpec describes the configuration for routing towards Qdrant clusters.



_Appears in:_
- [QdrantClusterRouting](#qdrantclusterrouting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterId` _string_ | ClusterId specifies the unique identifier of the cluster. |  |  |
| `fqdn` _string_ | The fully qualified domain name (also know as host).<br />For shared routing this will be used for SNI resolving. |  |  |
| `enabled` _boolean_ | Enabled specifies whether to enable ingress for the cluster or not. | true | Optional: \{\} <br /> |
| `shared` _boolean_ | Set if the cluster uses (at least one) shared loadbalancer.<br />Note that this doesn't mean it doesn't have a dedicated loadbalancer as well (e.g. during a migration from one to the other). |  | Optional: \{\} <br /> |
| `dedicated` _boolean_ | Set if the cluster uses (at least one) dedicated loadbalancer.<br />Note that this doesn't mean it doesn't have a shared loadbalancer as well (e.g. during a migration from one to the other). |  | Optional: \{\} <br /> |
| `tls` _boolean_ | TLS specifies whether tls is enabled or not at qdrant level. |  | Optional: \{\} <br /> |
| `servicePerNode` _boolean_ | ServicePerNode specifies whether the cluster should have a dedicated route for each node. | true | Optional: \{\} <br /> |
| `nodeIndexes` _integer array_ | NodeIndexes specifies the indexes of the individual nodes in the cluster. |  |  |
| `allowedSourceRanges` _string array_ | AllowedSourceRanges specifies the allowed CIDR source ranges for the ingress. |  | Optional: \{\} <br /> |
| `enableAccessLog` _boolean_ | If true enable (proxy) access log for this qdrant cluster. |  | Optional: \{\} <br /> |
| `multiAZ` _boolean_ | MultiAZ is true when the Qdrant cluster spans multiple availability<br />zones and traffic should be kept same-zone where possible. | false | Optional: \{\} <br /> |




