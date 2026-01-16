# Infrastructure Provisioners Reference

> **IMPORTANT**: This document serves as the central reference for all provisioners. Update this file whenever adding or modifying provisioners.

## Architecture Diagram

🎨 **[Architecture Diagram](https://excalidraw.com/#json=pFgZMbN3_eyQE45NoKOUN,Tp50y0Rlmq1lBsiz938Idw)**

---

## Provisioners Overview

| Provisioner | Type | Cloud | Description |
|-------------|------|-------|-------------|
| [Default](#default-provisioner) | `default` | AWS | IRSA Role, App Security Group, ECR Repository |
| [Cache](#cache-provisioner) | `cache` | AWS | ElastiCache Valkey cluster with secrets management |
| [RDS](#rds-provisioner) | `postgres` | AWS | RDS PostgreSQL instance with secrets management |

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

## Adding New Provisioners

1. Create a new `.provisioners.yaml` file in the appropriate cloud folder (e.g., `provisioners/aws/`)
2. Follow the existing provisioner structure with `uri`, `type`, `config_schema`, `resources`, `outputs`, and `expected_outputs`
3. Update this document with the new provisioner details
4. Run `go build` - the file will be automatically embedded via `embed.FS`
