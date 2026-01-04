package main

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"

	graphql_handler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/configs"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/event/handler"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/infra/graph"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/infra/grpc/pb"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/infra/grpc/service"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/infra/web/webserver"
	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/pkg/events"
	_ "github.com/go-sql-driver/mysql"
	"github.com/streadway/amqp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Load configuration from the specified path
	configs, err := configs.LoadConfig(".")
	if err != nil {
		panic(err)
	}

	// Connect to the database
	db, err := sql.Open(configs.DBDriver, fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", configs.DBUser, configs.DBPassword, configs.DBHost, configs.DBPort, configs.DBName))
	if err != nil {
		panic(err)
	}

	// Close the database connection when main function exits
	defer db.Close()

	// Set up RabbitMQ channel
	rabbitMQChannel := getRabbitMQChannel()

	// Set up event dispatcher and register event handlers
	eventDispatcher := events.NewEventDispatcher()
	eventDispatcher.Register("OrderCreated", &handler.OrderCreatedHandler{
		RabbitMQChannel: rabbitMQChannel,
	})

	// Create use cases
	createOrderUseCase := NewCreateOrderUseCase(db, eventDispatcher)

	// New addition for ListOrdersUseCase
	listOrderUseCase := NewListOrdersUseCase(db)

	// Start web server
	webserver := webserver.NewWebServer(configs.WebServerPort)
	webOrderHandler := NewWebOrderHandler(db, eventDispatcher)
	webserver.AddHandler("POST /order", webOrderHandler.Create)
	webserver.AddHandler("GET /order", webOrderHandler.List)
	fmt.Println("Starting web server on port", configs.WebServerPort)
	go webserver.Start()

	// Start gRPC server
	grpcServer := grpc.NewServer()
	createOrderService := service.NewOrderService(*createOrderUseCase, *listOrderUseCase)
	pb.RegisterOrderServiceServer(grpcServer, createOrderService)
	reflection.Register(grpcServer)
	fmt.Println("Starting gRPC server on port", configs.GRPCServerPort)
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", configs.GRPCServerPort))
	if err != nil {
		panic(err)
	}
	go grpcServer.Serve(lis)

	// Start GraphQL server
	srv := graphql_handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		CreateOrderUseCase: *createOrderUseCase,
		ListOrdersUseCase:  *listOrderUseCase,
	}}))
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)
	fmt.Println("Starting GraphQL server on port", configs.GraphQLServerPort)
	http.ListenAndServe(":"+configs.GraphQLServerPort, nil)
}

// getRabbitMQChannel establishes a connection to RabbitMQ and returns a channel
func getRabbitMQChannel() *amqp.Channel {
	// Connect to RabbitMQ server
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		panic(err)
	}

	// Create a channel
	ch, err := conn.Channel()
	if err != nil {
		panic(err)
	}

	return ch
}
