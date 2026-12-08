module day7

go 1.23.5

require loader v1.0.0

replace loader v1.0.0 => ../../../lib/go/loader

require utils v1.0.0

require github.com/aclements/go-z3 v0.0.0-20220809013456-4675d5f90ca5 // indirect

replace utils v1.0.0 => ../../../lib/go/utils
