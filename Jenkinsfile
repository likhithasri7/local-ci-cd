pipeline {
    agent any

    stages {

        stage('Clone Code') {
            steps {
                echo "Cloning from GitHub..."
            }
        }

        stage('Build Docker Image') {
            steps {
                sh 'docker build -t my-app:latest .'
            }
        }

        stage('Tag Image') {
            steps {
                sh 'docker tag my-app:latest localhost:5000/my-app:latest'
            }
        }

        stage('Push to Registry') {
            steps {
                sh 'docker push localhost:5000/my-app:latest'
            }
        }

        stage('Deploy to Kubernetes') {
            steps {
                sh 'kubectl apply -f jenkins.yaml'
            }
        }
    }
}