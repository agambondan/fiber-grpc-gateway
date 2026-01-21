pipeline {
  agent any
  stages {
    stage('Setup') {
      steps {
        sh 'go version'
      }
    }
    stage('Generate') {
      steps {
        sh 'if command -v buf >/dev/null 2>&1; then make generate; fi'
      }
    }
    stage('Lint') {
      steps {
        sh 'make lint'
      }
    }
    stage('Test') {
      steps {
        sh 'go test ./...'
      }
    }
  }
}
