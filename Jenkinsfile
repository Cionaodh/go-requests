pipeline {
    agent any
    options {
        skipDefaultCheckout()
        disableConcurrentBuilds()
        timeout(time: 15, unit: 'MINUTES')
    }
    stages {
        stage('Checkout') {
            steps {
                checkout scm
                script {
                    def commit = sh(script: 'git rev-parse --short=12 HEAD', returnStdout: true).trim()
                    env.APP_IMAGE = "go-requests:git-${commit}-${env.BUILD_NUMBER}"
                }
                sh 'git log -1 --oneline'
            }
        }
        stage('Build image') {
            steps {
                sh 'docker build --tag "$APP_IMAGE" .'
            }
        }
        stage('Run container') {
            steps {
                sh '''
                    set -eu
                    if docker container inspect go-requests-local >/dev/null 2>&1; then
                        docker container rm -f go-requests-local
                    fi
                    docker run -d --name go-requests-local --restart unless-stopped \
                        --publish 8080:8080 \
                        --mount type=volume,source=go-requests-local-data,target=/data \
                        "$APP_IMAGE"
                    sh infra/verify-http.sh http://go-requests-builder:8080/healthz
                '''
            }
        }
    }
}
