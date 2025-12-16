modbus/rtu
==========

[![Go Report Card](https://goreportcard.com/badge/github.com/bangzek/modbus/rtu)](https://goreportcard.com/report/github.com/bangzek/modbus/rtu)
[![Go Reference](https://pkg.go.dev/badge/github.com/bangzek/modbus/rtu.svg)](https://pkg.go.dev/github.com/bangzek/modbus/rtu)


The `modbus/rtu` package is a library for using Modbus RTU protocol in Go.
Currently, it supports only the Modbus Master role for controlling Modbus
Slave/Device. This allows you to build software that communicates with
Modbus-enabled devices via a serial port (RS-232/RS-485).

A simple example program demonstrating how to use the library is provided in
[rtu-demo](rtu-demo/).
