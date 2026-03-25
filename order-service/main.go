package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ThiagoDeMattiaScoti/order-service/internal/entity"
	"github.com/ThiagoDeMattiaScoti/order-service/proto/pb"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := "host=localhost user=postgres password=admin dbname=order port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil{
		panic("Não conectou  no banco")
	}

	db.AutoMigrate(&entity.Order{})

	return db
}

func chamarEntrega(client pb.DeliveryServiceClient){
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	req := &pb.DeliveryRequest{
		Item: "Abacate",
		Endereco: "Rua das bromélias",
		TempoEntregaEmMinutos: 10,
	}

	res, err := client.CreateDelivery(ctx, req)
	if err !=nil{
		log.Printf("Deu de criar a entrega nn")
		return
	}

	fmt.Println("Res do delivery: ", res.DeliveryId)
}

func main(){
	database := InitDB()
	server := gin.Default()

	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil{
		log.Fatalf("Não conectou no grpc: %v", err)
	}
	defer conn.Close()

	client := pb.NewDeliveryServiceClient(conn)

	chamarEntrega(client)

	server.GET("/pedido", func(c *gin.Context){
		var pedidos []entity.Order

		database.Find(&pedidos)

		c.JSON(200, pedidos)
	})

	server.POST("/pedidos",  func(c *gin.Context){
		var pedido entity.Order

		if err := c.ShouldBindJSON(&pedido); err != nil{
			c.JSON(400, gin.H{"error":"deu erro ai parcero"})
			return
		}

		if err := database.Create(&pedido).Error; err != nil{
			c.JSON(500, gin.H{"error":"errinho no banquinho"})
			return
		}

		deliveryReq := &pb.DeliveryRequest{
			Item: pedido.Item,
			Endereco: "xxx",
			TempoEntregaEmMinutos: 10,
		}

		go func(r *pb.DeliveryRequest){
			_, err := client.CreateDelivery(context.Background(), r)
			if err != nil{
				log.Println("Falha na integração")
			}
		}(deliveryReq)

		c.JSON(200, gin.H{
			"pedido":pedido,
		})
	})

	server.Run(":6969")

}