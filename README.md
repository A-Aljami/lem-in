# Lem-in

## Authors
- abdyusuf
- aalahmed

## Overview

**Lem-in** is a program crafted to simulate the movement of ants through an ant farm, ensuring they find the fastest route from the start room to the end room. It reads input from a file, validates this data, identifies all possible paths using Depth-First Search (DFS), filters out unique paths, and simulates the ants' movements along these paths.

## Key Features

- **Input Parsing**: Reads and verifies input data that describes rooms and tunnels.
- **Pathfinding**: Utilizes DFS to discover all potential paths from the start room to the end room.
- **Path Filtering**: Ensures each room is only visited once per ant by filtering out unique paths.
- **Ant Movement Simulation**: Simulates ants moving along the identified shortest paths.
- **Error Handling**: Detects and reports errors, including invalid room formats, duplicate rooms, unknown rooms in links, and missing start or end rooms.

## Usage

To run the program with a test file of your choice or using the provided examples, use the following commands:

```bash
go run main.go <your_input_file.txt>
