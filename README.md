# score-pulumi

A tool to convert [Score](https://score.dev) specifications into Pulumi YAML manifests for AWS infrastructure.

## Overview

`score-pulumi` translates platform-agnostic Score workload specifications into Pulumi YAML configurations. It uses a template-based provisioner system to generate AWS resources like RDS databases, Secrets Manager credentials, security groups, and more.

📖 **See [PROVISIONERS.md](PROVISIONERS.md) for a complete reference of all available provisioners and infrastructure resources.**

## Architecture

```mermaid
flowchart LR
    A[score.yaml] --> B[score-pulumi generate]
    B --> C[Load Provisioners]
    C --> D[Match Resources]
    D --> E[Execute Templates]
    E --> F[Pulumi.<environment>.yaml]
```

📖 **See [ARCHITECTURE.md](ARCHITECTURE.md) for a deep dive into the repository structure and command workflow.**

The tool follows this flow:

1. **Init**: Sets up `.score-pulumi` state directory and copies default provisioners
2. **Generate**: Reads Score files, matches resources to provisioners, executes templates, outputs Pulumi YAML 

---

## Getting Started

### Prerequisites

- Go 1.21 or later
- Basic understanding of [Score specification](https://docs.score.dev)

### Build

```bash
# Clone the repository
cd /Users/yogesh/work/code/devops/score-pulumi

# Install dependencies
go mod download

# Build the binary
go build -o score-pulumi ./cmd

# Or build all packages
go build ./...
```

### Run Tests

```bash
# Run all tests with coverage
make test

# Or manually
go test ./... -cover -race
```

### Try It Out

```bash
# 1. Initialize a new project
./score-pulumi init

# This creates:
# - .score-pulumi/          (state directory)
# - .score-pulumi/state.json
# - .score-pulumi/default.aws.provisioners.yaml
# - score.yaml              (sample Score file)

# 2. Generate Pulumi manifest from test data
./score-pulumi generate testdata/score-postgres.yaml -o Pulumi.uat.yaml -e uat

# 3. View the generated Pulumi YAML
cat Pulumi.uat.yaml
```

### Command Reference

#### `init`

Initialize a score-pulumi project in the current directory.

```bash
score-pulumi init [flags]

Flags:
  -f, --file string                   Score file to initialize (default "score.yaml")
  -p, --project string                Pulumi project name (defaults to directory name)
      --no-sample                     Skip sample score.yaml generation
      --no-default-provisioners       Skip default provisioners installation
```

#### `generate`

Convert Score files to Pulumi YAML manifest.

```bash
score-pulumi generate [score-files...] [flags]

Flags:
  -o, --output string        Output file (default "Pulumi.<environment>.yaml")
  -e, --environment string   Target environment (default "uat")
  -v, --verbose count        Increase log verbosity
```

---

## Making Changes

### Adding a New Default Provisioner

Provisioners are YAML templates that define how Score resources map to Pulumi resources.

#### 1. Create Provisioner File

Create a new file in `provisioners/default/`:

```yaml
- uri: template://custom/redis
  type: redis
  description: Provisions an AWS ElastiCache Redis cluster
  
  # Configuration variables required from Pulumi config
  config_schema:
    - name: vpcId
      type: string
      description: VPC ID for the Redis cluster
    - name: privateSubnetIds
      type: string
      description: Comma-separated subnet IDs
  
  # Pulumi resources template (Go template with Sprig functions)
  resources: |
    {{ .ResourcePrefix }}:
      type: aws:elasticache:Cluster
      properties:
        clusterId: {{ .ServiceName }}-{{ .Environment }}
        engine: redis
        nodeType: cache.t3.micro
        numCacheNodes: 1
        subnetGroupName: ${{"{"}}{{ .ResourcePrefix }}SubnetGroup.name{{"}"}}
    
    {{ .ResourcePrefix }}SubnetGroup:
      type: aws:elasticache:SubnetGroup
      properties:
        subnetIds:
          fn::split:
            - ","
            - ${privateSubnetIds}
  
  # Outputs available to Score workloads
  outputs: |
    host: ${{"{"}}{{ .ResourcePrefix }}.cacheNodes[0].address{{"}"}}
    port: 6379
  
  expected_outputs:
    - host
    - port
```

#### 2. Template Variables

Available in templates:

| Variable | Description | Example |
|----------|-------------|---------|
| `.ResourceId` | Resource ID from Score file | `"db"` |
| `.ResourcePrefix` | Prefixed resource name | `"db"` |
| `.ServiceName` | Workload name from metadata | `"my-service"` |
| `.Environment` | Target environment | `"uat"` or `"prod"` |
| `.Params` | Resource parameters | `map[string]interface{}` |
| `.Config` | Configuration values | `map[string]string` |

#### 3. Test Your Provisioner

```bash
# Create a test Score file (in testdata/)
cat > testdata/test-redis.yaml <<EOF
apiVersion: score.dev/v1b1
metadata:
  name: test-app
resources:
  cache:
    type: redis
EOF

# Init 
./score-pulumi init

# Generate
./score-pulumi generate testdata/test-redis.yaml -o test-output.yaml

# Verify output contains your resources
cat test-output.yaml
```

## References

- [Score Specification](https://docs.score.dev)
- [Pulumi YAML](https://www.pulumi.com/docs/languages-sdks/yaml/)
- [Sprig Template Functions](http://masterminds.github.io/sprig/)
