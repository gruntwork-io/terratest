module github.com/gruntwork-io/terratest

go 1.26.0

require (
	cloud.google.com/go v0.123.0 // indirect
	cloud.google.com/go/storage v1.62.3 // indirect
	github.com/aws/aws-lambda-go v1.55.1
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/google/go-containerregistry v0.22.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/hashicorp/go-version v1.9.0 // indirect
	github.com/hashicorp/hcl/v2 v2.26.0 // indirect
	github.com/hashicorp/terraform-json v0.29.0 // indirect
	github.com/jinzhu/copier v0.4.0 // indirect
	github.com/magiconair/properties v1.19.0
	github.com/mattn/go-zglob v0.0.2-0.20190814121620-e3c945676326 // indirect
	github.com/mitchellh/go-homedir v1.1.0 // indirect
	github.com/pquerna/otp v1.5.0 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/stretchr/testify v1.12.1
	github.com/tmccombs/hcl2json v0.6.9 // indirect
	github.com/zclconf/go-cty v1.20.1 // indirect
	golang.org/x/crypto v0.62.0
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	google.golang.org/api v0.276.0 // indirect
	google.golang.org/genproto v0.0.0-20260319201613-d00831a3d3e7 // indirect
	k8s.io/api v0.37.4
	k8s.io/apimachinery v0.37.4
	k8s.io/client-go v0.37.4
)

require (
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute/v6 v6.4.0
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/cosmos/armcosmos/v3 v3.4.0
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/mysql/armmysql v1.2.0
	github.com/aws/aws-sdk-go-v2 v1.51.1
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.76.2
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.356.1
	github.com/aws/aws-sdk-go-v2/service/ecs v1.109.1
	github.com/gruntwork-io/terratest/modules/core/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/database/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/docker/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/httphelper/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/opa/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/packer/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/ssh/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/terraform/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/teststructure/v2 v2.0.0-00010101000000-000000000000
)

require (
	cloud.google.com/go/cloudbuild v1.30.0 // indirect
	cloud.google.com/go/pubsub/v2 v2.6.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.24.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.15.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appcontainers/armappcontainers/v3 v3.1.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2 v2.3.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerinstance/armcontainerinstance/v2 v2.4.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerregistry/armcontainerregistry v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v6 v6.6.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/datafactory/armdatafactory/v9 v9.1.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/frontdoor/armfrontdoor v1.4.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/keyvault/armkeyvault v1.5.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/monitor/armmonitor v0.14.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v6 v6.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/operationalinsights/armoperationalinsights/v2 v2.0.2 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/postgresql/armpostgresql v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/privatedns/armprivatedns v1.3.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/recoveryservices/armrecoveryservices v1.6.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/recoveryservices/armrecoveryservicesbackup/v4 v4.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armsubscriptions v1.3.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/servicebus/armservicebus/v2 v2.0.0-beta.5 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage v1.8.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/synapse/armsynapse v0.8.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azcertificates v1.6.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azkeys v1.6.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets v1.5.1 // indirect
	github.com/apparentlymart/go-textseg/v17 v17.0.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.34.2 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.22.2 // indirect
	github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager v0.6.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/acm v1.56.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/autoscaling v1.84.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs v1.96.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecr v1.72.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecrpublic v1.50.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/iam v1.72.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/kms v1.65.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/lambda v1.122.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rds v1.139.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53 v1.76.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3 v1.119.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.53.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sns v1.50.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sqs v1.55.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssm v1.86.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.2 // indirect
	github.com/aws/smithy-go v1.31.2 // indirect
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/go-yaml v0.0.7 // indirect
	github.com/go-openapi/swag/cmdutils v0.30.1 // indirect
	github.com/go-openapi/swag/conv v0.30.1 // indirect
	github.com/go-openapi/swag/fileutils v0.30.1 // indirect
	github.com/go-openapi/swag/jsonutils v0.30.1 // indirect
	github.com/go-openapi/swag/loading v0.30.1 // indirect
	github.com/go-openapi/swag/mangling v0.30.1 // indirect
	github.com/go-openapi/swag/netutils v0.30.1 // indirect
	github.com/go-openapi/swag/pools v0.30.1 // indirect
	github.com/go-openapi/swag/stringutils v0.30.1 // indirect
	github.com/go-openapi/swag/typeutils v0.30.1 // indirect
	github.com/go-openapi/swag/yamlutils v0.30.1 // indirect
	github.com/gonvenience/idem v0.0.3 // indirect
	github.com/gonvenience/ytbx v1.5.0 // indirect
	github.com/hashicorp/go-getter/v2 v2.2.3 // indirect
	github.com/homeport/dyff v1.12.0 // indirect
	github.com/jackc/pgx/v5 v5.13.0 // indirect
	github.com/lib/pq v1.12.3 // indirect
	github.com/microsoft/go-mssqldb v1.12.0 // indirect
	github.com/mitchellh/hashstructure/v2 v2.0.2 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	google.golang.org/grpc v1.86.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	gotest.tools/v3 v3.5.2 // indirect
)

require (
	cel.dev/expr v0.27.0 // indirect
	cloud.google.com/go/auth v0.20.0 // indirect
	cloud.google.com/go/auth/oauth2adapt v0.3.0 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	cloud.google.com/go/iam v1.11.0 // indirect
	cloud.google.com/go/longrunning v0.13.0 // indirect
	cloud.google.com/go/monitoring v1.29.0 // indirect
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.13.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/internal v1.2.0 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.10.1 // indirect
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/GoogleCloudPlatform/opentelemetry-operations-go/exporter/metric v0.56.0 // indirect
	github.com/GoogleCloudPlatform/opentelemetry-operations-go/internal/resourcemapping v0.63.0 // indirect
	github.com/agext/levenshtein v1.2.3 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.8.1 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.19 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.19 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.31 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.20 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.21.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.2 // indirect
	github.com/bgentry/go-netrc v0.0.0-20140422174119-9fd32a8b3d3d // indirect
	github.com/boombuler/barcode v1.2.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/docker/cli v29.10.2+incompatible // indirect
	github.com/docker/docker-credential-helpers v0.9.14 // indirect
	github.com/emicklei/go-restful/v3 v3.14.0 // indirect
	github.com/envoyproxy/go-control-plane/envoy v1.40.1-0.20261014170222-9c4befd3c419 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.4 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/go-jose/go-jose/v4 v4.1.9 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.4 // indirect
	github.com/go-openapi/swag v0.30.1 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/golang-sql/civil v0.0.0-20220223132316-b832511892a9 // indirect
	github.com/golang-sql/sqlexp v0.1.0 // indirect
	github.com/gonvenience/bunt v1.4.3 // indirect
	github.com/gonvenience/neat v1.4.0 // indirect
	github.com/gonvenience/term v1.0.5 // indirect
	github.com/gonvenience/text v1.0.10 // indirect
	github.com/google/gnostic-models v0.7.3 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.26 // indirect
	github.com/googleapis/gax-go/v2 v2.22.0 // indirect
	github.com/gorilla/websocket v1.5.4-0.20250319132907-e064f32e3674 // indirect
	github.com/gruntwork-io/terratest/modules/aws/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/azure/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/gcp/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/helm/v2 v2.0.0-00010101000000-000000000000
	github.com/gruntwork-io/terratest/modules/k8s/v2 v2.0.0-00010101000000-000000000000
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-safetemp v1.0.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/lucasb-eyer/go-colorful v1.4.1 // indirect
	github.com/mattn/go-ciede2000 v0.0.0-20170301095244-782e8c62fec3 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mitchellh/go-ps v1.0.0 // indirect
	github.com/mitchellh/go-testing-interface v1.14.1 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/moby/spdystream v0.5.1 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/opencontainers/go-digest v1.0.0 // indirect
	github.com/opencontainers/image-spec v1.1.1 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/planetscale/vtprotobuf v0.6.1-0.20240319094008-0393e58bdf10 // indirect
	github.com/sergi/go-diff v1.4.5 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spiffe/go-spiffe/v2 v2.11.0 // indirect
	github.com/texttheater/golang-levenshtein v1.0.1 // indirect
	github.com/ulikunitz/xz v0.5.18 // indirect
	github.com/virtuald/go-ordered-json v0.0.0-20170621173500-b18e6e673d74 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.opencensus.io v0.24.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/detectors/gcp v1.48.0 // indirect
	go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.73.0 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.yaml.in/yaml/v2 v2.4.5 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261214173527-5f09e1c32006 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261214173527-5f09e1c32006 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/evanphx/json-patch.v4 v4.13.0 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
	k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad // indirect
	k8s.io/streaming v0.37.4 // indirect
	k8s.io/utils v0.0.0-20261209134722-0fdc4ec4e9cd // indirect
	sigs.k8s.io/json v0.0.0-20260909141634-11ed52e25bc5 // indirect
	sigs.k8s.io/randfill v1.0.0 // indirect
	sigs.k8s.io/structured-merge-diff/v6 v6.4.2 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)

// The root module (examples/ and test/) imports core/v2, which is not published
// yet. go.work resolves it for workspace builds, but `go mod tidy` (the CI tidy
// check) and any GOWORK=off build ignore go.work, so this replace is what lets
// them find core locally. Dev-only: the root module is not published in v2
// (consumers import the submodules directly), and this replace is never part of
// a release tag. As more tiers split out, the root gains one replace per submodule.
replace github.com/gruntwork-io/terratest/modules/core/v2 => ./modules/core

replace github.com/gruntwork-io/terratest/modules/ssh/v2 => ./modules/ssh

replace github.com/gruntwork-io/terratest/modules/httphelper/v2 => ./modules/httphelper

replace github.com/gruntwork-io/terratest/modules/aws/v2 => ./modules/aws

replace github.com/gruntwork-io/terratest/modules/azure/v2 => ./modules/azure

replace github.com/gruntwork-io/terratest/modules/database/v2 => ./modules/database

replace github.com/gruntwork-io/terratest/modules/docker/v2 => ./modules/docker

replace github.com/gruntwork-io/terratest/modules/gcp/v2 => ./modules/gcp

replace github.com/gruntwork-io/terratest/modules/helm/v2 => ./modules/helm

replace github.com/gruntwork-io/terratest/modules/k8s/v2 => ./modules/k8s

replace github.com/gruntwork-io/terratest/modules/opa/v2 => ./modules/opa

replace github.com/gruntwork-io/terratest/modules/packer/v2 => ./modules/packer

replace github.com/gruntwork-io/terratest/modules/terraform/v2 => ./modules/terraform

replace github.com/gruntwork-io/terratest/modules/teststructure/v2 => ./modules/teststructure
