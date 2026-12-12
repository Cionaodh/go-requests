

run:
	docker compose --env-file .lab/jenkins-agent.env -p go-requests-ci -f infra/jenkins.compose.yaml up -d