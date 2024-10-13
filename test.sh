#!bin/bash

for i in ./examples/*.txt
do
    echo output for test: $i
    go run main.go $i 
done