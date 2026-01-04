FROM ubuntu:26.04

RUN apt update

RUN apt install -y golang

WORKDIR /app

COPY ./server.go ./server.go 





