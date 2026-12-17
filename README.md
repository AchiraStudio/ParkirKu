# ParkirKu

A console parking management system written in Go. It tracks motorcycles and cars entering and leaving a parking lot, calculates hourly fees, and shows capacity and revenue reports.

Made by: Brian, Veno, Danu, Nathan, Nicholas

## Features

- Register a vehicle on entry (motor or mobil) with its plate number
- Check out a vehicle by plate; the fee is charged per started hour
- List parked vehicles and remaining capacity
- Revenue report split by vehicle type

| Item | Value |
|---|---|
| Motorcycle slots | 20 (Rp 2.000 / hour) |
| Car slots | 10 (Rp 5.000 / hour) |

Durations are rounded up to the next full hour.

## Requirements

- Go 1.18 or newer (standard library only, no external dependencies)

## Usage

```sh
go run ParkirKu.go
```

Or build a binary:

```sh
go build -o parkirku ParkirKu.go
./parkirku
```

Menu:

```
1. Kendaraan Masuk        (vehicle entry)
2. Kendaraan Keluar       (vehicle exit + payment)
3. Lihat Kendaraan Parkir (list parked vehicles)
4. Lihat Kapasitas Parkir (capacity)
5. Laporan Pendapatan     (revenue report)
6. Keluar                 (quit)
```

Example plate format: `B1234XYZ` (no spaces).

## Design notes

The program is written as a teaching exercise with deliberate restrictions. It uses only `fmt`, variables, `if`/`else`, `switch`, and `for`. It does not use arrays, slices, maps, structs, or user-defined functions.

Parking slots are 30 separate string variables (`motor1`–`motor20`, `mobil1`–`mobil10`). An empty string means the slot is free. Duplicate plates are rejected by checking every slot.

## Project structure

```
ParkirKu/
├── ParkirKu.go   # entire program (single file)
└── README.md
```

## Authors

- Brian
- Veno
- Danu
- Nathan
- Nicholas
