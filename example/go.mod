module github.com/amatsagu/tempest/v2-example

go 1.27

require (
	github.com/amatsagu/tempest/v2 v2.0.0
	github.com/joho/godotenv v1.5.1
)

require (
	github.com/oasisprotocol/curve25519-voi v0.0.0-20261124131029-91a58be5f96f // indirect
	golang.org/x/crypto v0.0.0-20220321153916-2c7772ba3064 // indirect
	golang.org/x/sys v0.0.0-20220325203850-36772127a21f // indirect
)

replace github.com/amatsagu/tempest/v2 => ../
