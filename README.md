# discover-publish-go

Go reimplementation of the Pennsieve dataset publishing workflow (formerly the
Scala `discover-publish` service). Runs as a one-shot container that performs
either the `publish-assets` or `finalize` step of a publish run.

Only **workflow version 5** is supported. Workflow v4 was retired in this port.

## Build

```
make build      # produces ./bin/publish
make test
```

## Usage

The binary is invoked once per step. The step is selected by the `PUBLISH_ACTION`
environment variable:

| `PUBLISH_ACTION` | What it does                                                                |
| ---------------- | --------------------------------------------------------------------------- |
| `publish-assets` | Streams package source files from the org Postgres schema, computes copy/keep/delete actions vs the prior published manifest, executes them against S3, copies banner/readme/changelog, and writes `publish.json` and `file-actions.json` to the publish bucket. |
| `finalize`       | Reads `publish.json` (and an optional intermediate metadata manifest), assembles the final `manifest.json`, computes total dataset size by listing S3, and writes `outputs.json`. |

## Environment variables

### Job inputs (every action)

| Var                     | Type     | Description                                                       |
| ----------------------- | -------- | ----------------------------------------------------------------- |
| `PUBLISH_ACTION`        | string   | `publish-assets` or `finalize`                                    |
| `WORKFLOW_ID`           | int      | Must be `5`                                                       |
| `EXPECT_PREVIOUS`       | bool     | Whether a prior `manifest.json` exists                            |
| `USER_ID`               | int      |                                                                   |
| `USER_FIRST_NAME`       | string   |                                                                   |
| `USER_LAST_NAME`        | string   |                                                                   |
| `USER_ORCID`            | string   |                                                                   |
| `USER_NODE_ID`          | string   |                                                                   |
| `ORGANIZATION_ID`       | int      | Drives Postgres `search_path`                                     |
| `ORGANIZATION_NODE_ID`  | string   |                                                                   |
| `ORGANIZATION_NAME`     | string   |                                                                   |
| `DATASET_ID`            | int      |                                                                   |
| `DATASET_NODE_ID`       | string   |                                                                   |
| `PUBLISHED_DATASET_ID`  | int      |                                                                   |
| `VERSION`               | int      |                                                                   |
| `CONTRIBUTORS`          | json     | `[{first_name, last_name, orcid, ...}, ...]`                      |
| `COLLECTIONS`           | json     | `[{name, ...}, ...]`                                              |
| `EXTERNAL_PUBLICATIONS` | json     | `[{doi, relationshipType}, ...]`                                  |
| `DOI`                   | string   | The DOI assigned to this published version                        |
| `S3_BUCKET`             | string   | The publish or embargo bucket (requester-pays)                    |
| `S3_PUBLISH_KEY`        | string   | Key prefix under `S3_BUCKET` for this publish                     |

### Postgres

| Var                  | Default     | Notes                                                |
| -------------------- | ----------- | ---------------------------------------------------- |
| `ENV`                | `DOCKER`    | If not `DOCKER`, RDS Proxy + IAM auth is used        |
| `RDS_PROXY_ENDPOINT` |             | Required when `ENV != DOCKER`                        |
| `REGION`             |             | Required when `ENV != DOCKER`                        |
| `POSTGRES_HOST`      | `localhost` |                                                      |
| `POSTGRES_PORT`      | `5432`      |                                                      |
| `POSTGRES_USER`      |             | Required                                             |
| `POSTGRES_PASSWORD`  |             | Required when `ENV == DOCKER`                        |
| `POSTGRES_DATABASE`  | `postgres`  |                                                      |

### S3

| Var                          | Default        | Notes                                            |
| ---------------------------- | -------------- | ------------------------------------------------ |
| `S3_REGION`                  | `us-east-1`    |                                                  |
| `S3_ASSET_BUCKET`            |                | Public dataset asset bucket                      |
| `S3_ASSET_KEY_PREFIX`        | `dataset-assets` |                                                |
| `S3_COPY_CHUNK_SIZE`         | `4294967296`   | 4 GiB; multipart chunk size                      |
| `S3_COPY_CHUNK_PARALLELISM`  | `8`            | Parallel chunk copies within a single object     |
| `S3_COPY_FILE_PARALLELISM`   | `4`            | Parallel file actions                            |

## S3 layout (workflow v5)

```
{publishedDatasetId}/publish.json            written by publish-assets
{publishedDatasetId}/file-actions.json       written by publish-assets
{publishedDatasetId}/banner.<ext>            asset bucket (public)
{publishedDatasetId}/readme.md               asset bucket (public)
{publishedDatasetId}/changelog.md            asset bucket (public)
{s3Key}/banner.<ext>                         publish bucket (requester-pays)
{s3Key}/readme.md                            publish bucket
{s3Key}/changelog.md                         publish bucket
{s3Key}/files/...                            publish bucket; package source files
{s3Key}/manifest.json                        written by finalize
{publishedDatasetId}/outputs.json            written by finalize
```
