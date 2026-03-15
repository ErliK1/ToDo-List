# TODO API

## Introduction

This is a simple CRUD ToDo API list made in Golang. Below you can find further information to run the program

## Prerequisites

1. Go
2. Docker 
3. Docker Compose 

Create an env file that will have the data:
```env
DB_USER=<user-of-db>
DB_PASS=<password-for-db-user>
```

## Running the app

### Correct directory
After cloning the repo, be sure that you are in the right repo:

```bash
cd ToDo-List
```

### Run the App

To run the app, start the docker container (be sure the env file has been created with the correct properties):

```bash
docker compose up --build
```

The App will run in port 8080


## API

Below you can find the current APIs supported by the app:

### Create A ToDo Object

To Create a ToDo Object, run the command below:

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"Name": "Example", "Description": "Example of Description"}'
```

### List All Objects
To get the ToDo List, run the command:

```bash
curl http://127.0.0.1:8080/todos  
```