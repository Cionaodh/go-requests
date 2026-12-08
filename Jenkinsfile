pipeline {
    agent { label 'lab-builder' }
    environment {
        VM_APP_URL = 'http://host.docker.internal:28085'
    }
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
                    python3 infra/check-app.py http://go-requests-builder:8080
                '''
            }
        }
        stage('Deploy with Ansible') {
            steps {
                withCredentials([
                    sshUserPrivateKey(credentialsId: 'go-requests-vm', keyFileVariable: 'VM_SSH_KEY'),
                    file(credentialsId: 'go-requests-vm-hosts', variable: 'VM_SSH_HOSTS')
                ]) {
                    sh '''
                        set -eu
                        mkdir -p .lab
                        docker image save --output .lab/image.tar "$APP_IMAGE"
                        APP_IMAGE_ID=$(docker image inspect --format '{{.Id}}' "$APP_IMAGE")
                        ansible-playbook -i infra/inventory.ini infra/deploy-image.yml \
                            --private-key "$VM_SSH_KEY" \
                            --ssh-common-args "-o StrictHostKeyChecking=yes -o UserKnownHostsFile=$VM_SSH_HOSTS -o IdentitiesOnly=yes" \
                            -e "image_ref=$APP_IMAGE" -e "image_id=$APP_IMAGE_ID" \
                            -e "image_archive=$WORKSPACE/.lab/image.tar"
                        sh infra/verify-http.sh "$VM_APP_URL/healthz"
                        python3 infra/check-app.py "$VM_APP_URL"
                        rm -f .lab/image.tar
                    '''
                }
            }
        }
    }
}
