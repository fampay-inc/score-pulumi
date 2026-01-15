# Score-Pulumi Architecture & Workflow

This document explains the internal workings of `score-pulumi`, detailing how the CLI commands, provisioners, and template engine interact to generate infrastructure code.

## 1. Build Process (`go build`)

The command `go build -o score-pulumi ./cmd` compiles the Go source code into a binary.

- **Embedding Provisioners**: The `internal/command/init.go` file uses the `//go:embed provisioners` directive. This tells the Go compiler to find the `internal/command/provisioners` directory (containing `aws/default.provisioners.yaml`, etc.) and bake its contents directly into the binary file.
- **Result**: The final `score-pulumi` executable contains all the default provisioner templates, making it self-contained.

## 2. Initialization (`init`)

The command `./score-pulumi init --no-sample` sets up the local project state.

**Flow:**
1.  **Check State**: Checks if `.score-pulumi` directory exists.
2.  **Extract Provisioners**: 
    - It walks through the embedded filesystem (the baked-in provisioners).
    - It extracts each `.provisioners.yaml` file (e.g., `default`, `rds`, `cache`).
    - It writes them to the local `.score-pulumi/` directory.
    - **Why?** This allows users to view and modify the standard provisioners locally if needed without recompiling.
3.  **Create State**: Initializes a `state.json` (if not present) to track project metadata.

## 3. Generation (`generate`)

The command `./score-pulumi generate testdata/score-postgres.yaml ...` is the core engine.

**Flow:**

### Step A: Loading Phase
1.  **Load State**: Reads `.score-pulumi/state.json`.
2.  **Load Provisioners** (`internal/provisioners/loader`):
    - Scans `.score-pulumi/*.provisioners.yaml`.
    - Reads each file.
    - **Parsing**:
        - Checks the `uri`. If it starts with `template://`, it uses the `templateprov` parser.
        - The `templateprov` parser prepares the Go templates defined in `resources` and `outputs` blocks of the YAML.
3.  **Load Score File**: Reads and parses the user's `score.yaml` (or `testdata/score-postgres.yaml`).

### Step B: Conversion Logic (`internal/pulumi/convert.go`)

This is where the "magic" happens. The `Convert` function orchestrates the translation.

1.  **Auto-Injection (Default Resource)**:
    - Checks if the Score file defines a resource of type `default`.
    - If missing, it **injects** a virtual resource: `default: {type: "default"}`.
    
2.  **Ordering**:
    - It constructs an execution order ensuring the `default` resource is processed **FIRST**.
    - All other resources follow.

3.  **Provisioning Loop**:
    - Iterates through resources in the determined order.
    - **Matching**: Finds a loaded provisioner that matches the resource `type` (e.g., `postgres` matches `rds.provisioners.yaml`).
    
    - **Execution (`Provision` method)**:
        - Creates a `ProvisionContext` containing `ServiceName`, `Environment`, and `Config`.
        - **Template Expansion**: The `templateprov` engine executes the Go templates within the provisioner YAML.
            - Example: `{{ .ResourcePrefix }}IrsaRole` becomes `my-service-uat-IrsaRole`.
            - Example: `${irsaRoleName}` in the YAML becomes a Pulumi input reference.
        - **Output Capture**: 
            - If processing the `default` provisioner, it captures its declared outputs (e.g., `irsaRoleName`).
            - It saves these into a `sharedConfig` map.
            
    - **Config Propagation**:
        - When processing subsequent resources (like RDS), it **injects** the `sharedConfig` (containing `irsaRoleName`) into their context.
        - This allows the RDS provisioner templates to reference `${irsaRoleName}` successfully.

### Step C: Assembly & Output
1.  **Merge**: As each resource is provisioned, its generated Pulumi resources (maps of YAML) are merged into a single `Project` struct.
2.  **Marshal**: The `Project` struct is marshaled into the final `Pulumi.uat.yaml` file.

## Key Concepts

- **Provisioners as Templates**: Provisioners are just YAML files containing Go templates (`{{ .Params.foo }}`) that generate Pulumi YAML.
- **Implicit Dependency**: The system enforces `default` -> `others` dependency via code logic in `convert.go`, not by explicit dependency graphs.
- **Output Passing**: Data flows from `default` outputs -> `sharedConfig` -> `other provisioners' input config`.
