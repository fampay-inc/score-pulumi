- score.yaml to have all the desired values for type rds and cache (minimal required only)
    - Default
        - Application Ports in SG
    - RDS
        - instanceClass
        - engineVersion
        - allocatedStorage
    - Cache
        - nodeType
- Add conditional support for all the optional parameters
- Test with final pulumi up and destroy in UAT
- Add other provisioners
- Test Cases

RDS
- App User/ Clone User/ Root User
- Owlpost User
- Read User (metabase)
- Replication Slot/ Publication
- Existing Pulumi IAC
S3
Sentry


K8s
- Local: Nginx Setup
- Production: how to map prod service urls (maybe coming from service spec)
- Envoy in score