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
        stage('Deploy with Ansible') {
            steps {
                sh '''
                    set -eu
                    mkdir -p .lab
                    docker image save --output .lab/image.tar "$APP_IMAGE"
                    APP_IMAGE_ID=$(docker image inspect --format '{{.Id}}' "$APP_IMAGE")
                    ansible-playbook -i infra/inventory.ini infra/deploy-image.yml \
                        --private-key /run/lab-ssh/id_ed25519 \
                        -e "image_ref=$APP_IMAGE" -e "image_id=$APP_IMAGE_ID" \
                        -e "image_archive=$WORKSPACE/.lab/image.tar"
                    sh infra/verify-http.sh http://go-requests-server:8085/healthz
                    rm -f .lab/image.tar
                '''
            }
        }
    }
}
