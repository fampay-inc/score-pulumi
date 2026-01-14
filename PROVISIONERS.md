# Infrastructure Provisioners Reference

> **IMPORTANT**: This document serves as the central reference for all provisioners. Update this file whenever adding or modifying provisioners.

## Architecture Diagram

<!-- Replace the URL below with your Excalidraw public link -->
![Architecture Diagram](https://excalidraw.com/#json=YOUR_EXCALIDRAW_ID)

---

## Provisioners Overview

| Provisioner | Type | Cloud | Description |
|-------------|------|-------|-------------|
| [Cache](#cache-provisioner) | `cache` | AWS | ElastiCache Valkey cluster with secrets management |
| [RDS](#rds-provisioner) | `postgres` | AWS | RDS PostgreSQL instance with secrets management |
| [Security Group](#security-group-provisioner) | `securityGroup` | AWS | EC2 Security Group for application workloads |

---

## AWS Provisioners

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
| `{{ .ResourcePrefix }}SubnetGroup` | `aws:elasticache:SubnetGroup` | Subnet group for cache cluster |
| `{{ .ResourcePrefix }}SG` | `aws:ec2:SecurityGroup` | Security group (port 6379) |
| `{{ .ResourcePrefix }}KmsKey` | `aws:kms:Key` | Encryption key for at-rest encryption |
| `{{ .ResourcePrefix }}ParameterGroup` | `aws:elasticache:ParameterGroup` | Valkey 8 parameter group (cluster-enabled) |
| `{{ .ResourcePrefix }}` | `aws:elasticache:ReplicationGroup` | Valkey cluster with replication |

**Config Required**:
- `vpcId` - VPC ID
- `privateSubnetIds` - Comma-separated subnet IDs
- `appSgId` - Application security group ID
- `bastionHost` (optional) - Bastion host security group
- `eksCluster` (optional) - EKS cluster security group

**Outputs**: `host`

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
| `{{ .ResourcePrefix }}SubnetGroup` | `aws:rds:SubnetGroup` | DB subnet group |
| `{{ .ResourcePrefix }}SG` | `aws:ec2:SecurityGroup` | Security group (port 5432) |
| `{{ .ResourcePrefix }}KmsKey` | `aws:kms:Key` | Encryption key |
| `{{ .ResourcePrefix }}ParameterGroup` | `aws:rds:ParameterGroup` | PostgreSQL 16 parameters |
| `{{ .ResourcePrefix }}` | `aws:rds:Instance` | RDS PostgreSQL instance |
| `{{ .ResourcePrefix }}AppPassword` | `random:RandomPassword` | App-level database password |
| `{{ .ResourcePrefix }}AppCredsSecret` | `aws:secretsmanager:Secret` | Store app credentials |
| `{{ .ResourcePrefix }}AppCredsSecretVersion` | `aws:secretsmanager:SecretVersion` | App credential values |
| `{{ .ResourcePrefix }}AppCredsAccessPolicy` | `aws:iam:Policy` | Allow EKS pods to access app secrets |

**Config Required**:
- `vpcId` - VPC ID
- `privateSubnetIds` - Comma-separated subnet IDs
- `appSgId` - Application security group ID
- `bastionHost` (optional) - Bastion host security group

**Outputs**: `host`, `dbName`

---

### Security Group Provisioner

**File**: [`sg.provisioners.yaml`](internal/command/provisioners/aws/sg.provisioners.yaml)  
**Type**: `securityGroup`  
**Purpose**: Provisions an AWS EC2 Security Group for application workloads.

| Resource | AWS Type | Purpose |
|----------|----------|---------|
| `app{{ .ResourcePrefix }}` | `aws:ec2:SecurityGroup` | App security group (ports 4000-4003) |

**Config Required**:
- `vpcId` - VPC ID
- `albSg` - ALB security group ID

**Outputs**: `appSgId`

---

## Adding New Provisioners

1. Create a new `.provisioners.yaml` file in the appropriate cloud folder (e.g., `provisioners/aws/`)
2. Follow the existing provisioner structure with `uri`, `type`, `config_schema`, `resources`, `outputs`, and `expected_outputs`
3. Update this document with the new provisioner details
4. Run `go build` - the file will be automatically embedded via `embed.FS`
