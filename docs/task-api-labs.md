# Task API practice guide

Use the [existing MySQL service](../01-go/06-database/02-mysql-repository) throughout. Start each lab with a prediction, make one change and record the command, result and recovery step. Use synthetic tasks and keep secrets out of screenshots.

## First session · follow a request

1. Start the stack and run the [smoke check](../README.md#run-the-api). Pick the ID printed in the PATCH path.
2. Trace the second PATCH through the handler, service and repository. Find the line that prevents a second audit entry. Check the row in MySQL.
3. Run the [database outage exercise](../README.md#try-a-database-outage). Explain which probe should control routing and which should trigger a process restart.

Done when you can reproduce a 409 and a 503, explain their different causes and restore the service.

## Next session · test your own change

Read [routes_test.go](../01-go/06-database/02-mysql-repository/routes_test.go). Add a test for a cancelled request to `GET /ready`. Cancel the request context before dispatch, then check that the injected ping sees cancellation. Temporarily replace the parent context with `context.Background()` to prove the test catches a regression. Restore the original code and rerun the tests.

## Four extension labs

These are follow-up exercises. The local Compose stack provides the starting point. Use a separate branch per lab.

| Lab | Reference | Change to build | Evidence to keep |
| --- | --- | --- | --- |
| 1 · Monitoring | [techiescamp, project 04](https://github.com/techiescamp/devops-projects/tree/main/04-prometheus-observability-stack) | Add an HTTP request counter with bounded route and status labels. Scrape `api:8081` from Prometheus on the Compose network. Graph conflicts in Grafana. | Run the smoke check twice. Show two additional 409 responses with no task IDs in the labels. |
| 2 · Rollout | [Azure DevOps labs](https://github.com/thomast1906/DevOps-Journey-Using-Azure-DevOps) | Recreate the release sequence in a disposable local kind cluster. Use a separate test MySQL Service with both tables and an untracked Secret for the DSN. Point probes at `/health` and `/ready`. Load two versioned API images. | Roll from v1 to v2 and back. Check the image tag and read the same task after each rollout. |
| 3 · Terraform | [GKE module wiring](https://github.com/Artemmkin/terraform-kubernetes/blob/master/my-cluster/main.tf) | Sketch which outputs feed the cluster and node pool. Implement a small provider-free module using `cidrsubnet`. | For `10.0.0.0/16`, derive two different /24s. Check the outputs in `terraform console`. |
| 4 · CI | [VPC workflow](https://github.com/GovindSingh9447/VPC-Terraform-Github-Action/blob/main/.github/workflows/deploy.yml) | Read the deployment flow. In your own module directory run `terraform fmt -check -recursive`, `terraform init -backend=false` and `terraform validate`. Keep cloud credentials and apply steps out of this lab. | Introduce one formatting error, capture a nonzero exit code, fix it and rerun all three checks. |

The Nginx manifests under `deploy/k8s` remain a separate exercise. A Compose hostname only resolves on its own network. Use the in-cluster MySQL Service name for the rollout lab.
