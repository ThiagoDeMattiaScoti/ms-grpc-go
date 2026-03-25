package main

import (
	"context"
	"log"
	"net"

	"github.com/ThiagoDeMattiaScoti/delivery-service/internal/entity"
	"github.com/ThiagoDeMattiaScoti/delivery-service/proto/pb"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type deliveryServer struct{
	pb.UnimplementedDeliveryServiceServer
	DB *gorm.DB
}

func InitDB() *gorm.DB{
	dsn := "host=localhost user=postgres password=admin dbname=delivery port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Vixi")
	}

	db.AutoMigrate(&entity.Delivery{})

	return db
}

func (d *deliveryServer) CreateDelivery(ctx context.Context, req *pb.DeliveryRequest) (*pb.DeliveryResponse, error){
	delivery := entity.Delivery{
		Item: req.Item,
		Endereco: req.Endereco,
		TempoEntregaEmMinutos: int(req.TempoEntregaEmMinutos),
	}

	if err := d.DB.Create(&delivery).Error; err != nil{
		return nil, err
	}

	return &pb.DeliveryResponse{
		DeliveryId: uint32(delivery.ID),
	}, nil
}

func main() {
	server := gin.Default()

	database := InitDB()

	meuAtendente := &deliveryServer{
		DB: database,
	}

	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil{
			log.Fatalf("Erro ao abrir porta gRPC")
		}

		grpcServer := grpc.NewServer()

		pb.RegisterDeliveryServiceServer(grpcServer, meuAtendente)

		if err := grpcServer.Serve(lis); err != nil{
			log.Fatalf("Erro ao rodar grpc")
		}
	}()
	

	server.GET("/ping", func(c *gin.Context){
		c.JSON(200, gin.H{"message":"pong do delivery"})
	})

	server.POST("/delivery", func(c *gin.Context){
		var deliveries []entity.Delivery
		if err := database.Find(&deliveries).Error; err != nil{
			c.JSON(400, gin.H{"error":"error"})
			return
		}
		c.JSON(200, gin.H{"deliveries":deliveries})
	})

	server.Run(":6060")
}