migrate create -ext sql -dir migrations init

migrate -path ./migrations -database "postgres://USER:PASSWORD@localhost:5432/blog_db?sslmode=disable" down 1
