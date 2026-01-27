# Infrastructure Provisioners Reference

> **IMPORTANT**: This document serves as the central reference for all provisioners. Update this file whenever adding or modifying provisioners.

## Architecture Diagram

🎨 **[Architecture Diagram](https://excalidraw.com/#json=HQg3gebmqMchaiH2CaUmw,nCoNLwYS1OHoeFnA3n1_RQ)**

---

## Provisioners Overview

| Provisioner | Type | Cloud | Description |
|-------------|------|-------|-------------|
| [Default](#default-provisioner) | `default` | AWS | IRSA Role, App Security Group, ECR Repository |
| [Cache](#cache-provisioner) | `cache` | AWS | ElastiCache Valkey cluster with secrets management |
| [RDS](#rds-provisioner) | `postgres` | AWS | RDS PostgreSQL instance with secrets management |
| [MSK](#msk-provisioner) | `msk` | AWS | MSK SASL/SCRAM credentials with secrets management |
| [Sentry](#sentry-provisioner) | `sentry` | AWS | Sentry project with DSN key for error tracking |
| [S3](#s3-provisioner) | `s3` | AWS | S3 bucket with KMS encryption and IAM access |

---

## AWS Provisioners

### Default Provisioner

**File**: [`default.provisioners.yaml`](internal/command/provisioners/aws/default.provisioners.yaml)  
**Type**: `default`  
**Purpose**: Provisions common infrastructure for application workloads - IRSA role for EKS, App Security Group, and ECR Repository.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `{{ .ResourcePrefix }}IrsaRole` | `aws:iam:Role` | IRSA role for EKS service accounts |
| `{{ .ResourcePrefix }}AppSG` | `aws:ec2:SecurityGroup` | App security group (ports 4000-4003) |
| `{{ .ResourcePrefix }}EcrRepo` | `aws:ecr:Repository` | Container registry for app images |

**Config Required**:
- `vpcId` - VPC ID
- `albSg` - ALB security group ID
- `oidcProviderArn` - EKS OIDC provider ARN
- `oidcProviderUrl` - EKS OIDC provider URL
- `k8sNamespace` - Kubernetes namespace
- `k8sServiceAccount` - Kubernetes service account name

**Outputs**: `irsaRoleArn`, `irsaRoleName`, `appSgId`, `ecrRepoUrl`

---

### Cache Provisioner

**File**: [`cache.provisioners.yaml`](internal/command/provisioners/aws/cache.provisioners.yaml)  
**Type**: `cache`  
**Purpose**: Provisions an AWS ElastiCache Valkey cluster with credentials stored in Secrets Manager.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `{{ .ResourcePrefix }}Password` | `random:RandomPassword` | Auth token for Redis/Valkey |
| `{{ .ResourcePrefix }}CredsSecret` | `aws:secretsmanager:Secret` | Store cache credentials |
| `{{ .ResourcePrefix }}CredsSecretVersion` | `aws:secretsmanager:SecretVersion` | Credential values (username/password) |
| `{{ .ResourcePrefix }}CredsAccessPolicy` | `aws:iam:Policy` | Allow EKS pods to access secrets |
| `{{ .ResourcePrefix }}CredsIrsaAttachment` | `aws:iam:RolePolicyAttachment` | Attach policy to IRSA role |
| `{{ .ResourcePrefix }}SubnetGroup` | `aws:elasticache:SubnetGroup` | Subnet group for cache cluster |
| `{{ .ResourcePrefix }}SG` | `aws:ec2:SecurityGroup` | Security group (port 6379) |
| `{{ .ResourcePrefix }}KmsKey` | `aws:kms:Key` | Encryption key for at-rest encryption |
| `{{ .ResourcePrefix }}ParameterGroup` | `aws:elasticache:ParameterGroup` | Valkey 8 parameter group (cluster-enabled) |
| `{{ .ResourcePrefix }}` | `aws:elasticache:ReplicationGroup` | Valkey cluster with replication |

**Score Parameters (Optional):**
| Name | Description | Default |
|------|-------------|---------|
| `nodeType` | The ElastiCache node type | `cache.r6g.large` |

**Config Required**:
- `vpcId` - VPC ID
- `privateSubnetIds` - Comma-separated subnet IDs
- `appSgId` - Application security group ID
- `irsaRoleName` - IRSA role name (from default provisioner)

**Outputs**: `cacheHost`

---

### RDS Provisioner

**File**: [`rds.provisioners.yaml`](internal/command/provisioners/aws/rds.provisioners.yaml)  
**Type**: `postgres`  
**Purpose**: Provisions an AWS RDS PostgreSQL instance with credentials stored in Secrets Manager.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `{{ .ResourcePrefix }}RootPassword` | `random:RandomPassword` | Root database password |
| `{{ .ResourcePrefix }}RootCredsSecret` | `aws:secretsmanager:Secret` | Store root credentials |
| `{{ .ResourcePrefix }}RootCredsSecretVersion` | `aws:secretsmanager:SecretVersion` | Root credential values |
| `{{ .ResourcePrefix }}RootCredsAccessPolicy` | `aws:iam:Policy` | Allow EKS pods to access root secrets |
| `{{ .ResourcePrefix }}RootCredsIrsaAttachment` | `aws:iam:RolePolicyAttachment` | Attach root policy to IRSA role |
| `{{ .ResourcePrefix }}SubnetGroup` | `aws:rds:SubnetGroup` | DB subnet group |
| `{{ .ResourcePrefix }}SG` | `aws:ec2:SecurityGroup` | Security group (port 5432) |
| `{{ .ResourcePrefix }}KmsKey` | `aws:kms:Key` | Encryption key |
| `{{ .ResourcePrefix }}ParameterGroup` | `aws:rds:ParameterGroup` | PostgreSQL 16 parameters |
| `{{ .ResourcePrefix }}` | `aws:rds:Instance` | RDS PostgreSQL instance |
| `{{ .ResourcePrefix }}AppPassword` | `random:RandomPassword` | App-level database password |
| `{{ .ResourcePrefix }}AppCredsSecret` | `aws:secretsmanager:Secret` | Store app credentials |
| `{{ .ResourcePrefix }}AppCredsSecretVersion` | `aws:secretsmanager:SecretVersion` | App credential values |
| `{{ .ResourcePrefix }}AppCredsAccessPolicy` | `aws:iam:Policy` | Allow EKS pods to access app secrets |
| `{{ .ResourcePrefix }}AppCredsIrsaAttachment` | `aws:iam:RolePolicyAttachment` | Attach app policy to IRSA role |

**Score Parameters (Optional):**
| Name | Description | Default |
|------|-------------|---------|
| `instanceClass` | The RDS instance class | `db.t4g.medium` |
| `engineVersion` | Postgres engine version (family derived from major version) | `16.4` |
| `allocatedStorage` | Initial storage size in GB | `30` |

**Config Required**:
- `vpcId` - VPC ID
- `privateSubnetIds` - Comma-separated subnet IDs
- `appSgId` - Application security group ID
- `irsaRoleName` - IRSA role name (from default provisioner)

**Outputs**: `host`, `dbName`

---

### MSK Provisioner

**File**: [`msk.provisioners.yaml`](internal/command/provisioners/aws/msk.provisioners.yaml)  
**Type**: `msk`  
**Purpose**: Provisions MSK SASL/SCRAM credentials stored in Secrets Manager and associates them with an existing MSK cluster.

> **Note**: This provisioner does not create a new MSK cluster. It creates the authentication resources needed to connect to an existing shared MSK cluster.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `{{ .ResourcePrefix }}KmsKey` | `aws:kms:Key` | Encryption key for secrets at rest |
| `{{ .ResourcePrefix }}KmsAlias` | `aws:kms:Alias` | Alias for the KMS key |
| `{{ .ResourcePrefix }}Password` | `random:RandomPassword` | Random password for MSK user |
| `{{ .ResourcePrefix }}CredsSecret` | `aws:secretsmanager:Secret` | Store MSK credentials |
| `{{ .ResourcePrefix }}CredsSecretVersion` | `aws:secretsmanager:SecretVersion` | Credential values (username/password) |
| `{{ .ResourcePrefix }}CredsAccessPolicy` | `aws:iam:Policy` | Allow EKS pods to access secrets |
| `{{ .ResourcePrefix }}CredsIrsaAttachment` | `aws:iam:RolePolicyAttachment` | Attach policy to IRSA role |
| `{{ .ResourcePrefix }}ScramAssociation` | `aws:msk:ScramSecretAssociation` | Associate secret with MSK cluster |
| `{{ .ResourcePrefix }}SgIngressRule` | `aws:ec2:SecurityGroupRule` | Allow ingress from App SG to MSK SG (ports 9092-9098) |

**Score Parameters (Optional):**
| Name | Description | Default |
|------|-------------|---------|
| `username` | MSK SASL/SCRAM username | `{serviceName}MskUser` |
| `topics` | List of topics to create (name, partitions, replicationFactor, config) | `[]` |

**Config Required**:
- `mskClusterArn` - ARN of the existing MSK cluster
- `irsaRoleName` - IRSA role name (from default provisioner)

**Outputs**: `mskSecretArn`, `mskUsername`

---

### Sentry Provisioner

**File**: [`sentry.provisioners.yaml`](internal/command/provisioners/aws/sentry.provisioners.yaml)  
**Type**: `sentry`  
**Purpose**: Provisions a Sentry project with DSN key for error tracking.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `{{ .ResourcePrefix }}SentryProvider` | `pulumi:providers:sentry` | Sentry Provider for self-hosted instance |
| `{{ .ResourcePrefix }}Project` | `sentry:SentryProject` | Sentry Project |
| `{{ .ResourcePrefix }}Key` | `sentry:SentryKey` | Sentry DSN Key |

**Config Required**:
- `sentryBaseUrl` - Sentry Base URL
- `sentryOrg` - Sentry Organization Slug
- `sentryTeam` - Sentry Team Slug
- `sentryToken` - Sentry Auth Token

**Outputs**: `sentryProjectSlug`, `sentryDsn`

---

---

### S3 Provisioner

**File**: [`s3.provisioners.yaml`](internal/command/provisioners/aws/s3.provisioners.yaml)  
**Type**: `s3`  
**Purpose**: Provisions an AWS S3 bucket with server-side encryption and IAM access.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `{{ .ResourcePrefix }}KmsKey` | `aws:kms:Key` | Encryption key for S3 bucket |
| `{{ .ResourcePrefix }}Bucket` | `aws:s3:Bucket` | Private S3 bucket with encryption |
| `{{ .ResourcePrefix }}PublicAccessBlock` | `aws:s3:BucketPublicAccessBlock` | Block all public access |
| `{{ .ResourcePrefix }}AccessPolicy` | `aws:iam:Policy` | IAM policy for bucket access |
| `{{ .ResourcePrefix }}IrsaAttachment` | `aws:iam:RolePolicyAttachment` | Attach policy to IRSA role |

**Score Parameters (Optional):**
| Name | Description | Default |
|------|-------------|---------|
| `bucketPrefix` | Prefix for the bucket name | `{serviceName}` |
| `versioning` | Enable bucket versioning | `false` |

**Config Required**:
- `irsaRoleName` - IRSA role name (from default provisioner)

**Outputs**: `bucketName`, `bucketArn`

---

## Adding New Provisioners

1. Create a new `.provisioners.yaml` file in the appropriate cloud folder (e.g., `provisioners/aws/`)
2. Follow the existing provisioner structure with `uri`, `type`, `config_schema`, `resources`, `outputs`, and `expected_outputs`
3. Update this document with the new provisioner details
4. Run `go build` - the file will be automatically embedded via `embed.FS`

