# Pathfinder

Hive Helsinki team project by Amankeldi Kurban and Xinyu Wang.

## Overview

Pathfinder is a train scheduling program written in Go. Given a railway network, a start station, an end station, and a number of trains, the program generates a movement schedule that delivers all trains to the destination in as few turns as possible while respecting the project constraints.

The simulation follows these rules:

* Only one train may occupy an intermediate station at any time.
* The start and destination stations have unlimited capacity.
* Every train follows one fixed route from start to destination.
* All trains attempt to move simultaneously during each turn.

---

# Algorithm

## 1. Parse the Railway Network

The input file is parsed into an undirected graph.

Before execution, the parser validates the input format and constructs:

* stations as graph vertices,
* railway connections as graph edges.

If any invalid input is detected, the program terminates with an appropriate error message.

---

## 2. Generate Candidate Paths

The program performs a breadth-first search (BFS) to generate multiple shortest candidate paths between the start and destination stations.

Only simple paths (paths without repeated stations) are considered.

These candidate paths provide multiple routing alternatives for the optimizer.

---

## 3. Train Allocation

Given a set of candidate paths, trains are assigned using a greedy allocation algorithm.

Each path receives a score based on three factors:

```text
Score =
Path Length
+ Assigned Train Count
+ Bottleneck Penalty
```

where:

* **Path Length** favors shorter routes.
* **Assigned Train Count** balances trains across different paths.
* **Bottleneck Penalty** discourages assigning trains to routes that reuse congested railway segments.

At each step, the train is assigned to the path with the lowest score.

---

## 4. Train Simulation

After the allocation phase, a complete simulation is performed.

During every turn:

1. trains are ordered according to the movement strategy,
2. each train attempts to move one station forward,
3. station & track occupancy constraints are enforced,
4. all successful movements are recorded.

The simulation ends when every train reaches the destination.

---

## 5. Path Set Optimization

Rather than evaluating only one collection of candidate paths, the optimizer searches multiple possible path sets.

For each candidate path subset, the program performs:

1. greedy train allocation,
2. complete train simulation,
3. evaluation of the total number of turns.

The optimizer compares every simulation result and selects the solution requiring the fewest turns.

This allows the program to avoid path combinations that appear individually efficient but create unnecessary congestion when multiple trains are scheduled simultaneously.

---

# Extra Features

## Advanced Error Handling

The program performs extensive input validation, including:

* invalid file format
* malformed station definitions
* malformed connection definitions
* duplicate station names
* duplicate station coordinates
* duplicate railway connections
* self-loop connections
* connections to undefined stations
* disconnected railway networks
* missing start or destination stations
* identical start and destination stations
* invalid train count

Meaningful error messages are returned whenever invalid input is detected.

---

## Comprehensive Test Cases

A suite of tests have been created in advance, covering the cases described in the project review. It covers 6 main test samples and calculates total execution time for running the tests

To run the test go to the acceptance directory and run command 

```bash
go test -v
```

---

# Usage

```bash
go run . <network_file> <start_station> <end_station> <number_of_trains>
```

Example:

```bash
go run . acceptance/testdata/case1/input.txt bond_square space_port 4
```

---

# Authors

Amankeldi Kurban & Xinyu Wang

