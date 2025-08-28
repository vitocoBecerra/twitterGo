package main

import (
	"context"
	"fmt"
	"os"
	"twitterGo/awsgo"

	"github.com/aws/aws-lambda-go/events"
	lambda "github.com/aws/aws-lambda-go/lambda"
)

func main() {

	lambda.Start(EjecutoLambda)

}

func EjecutoLambda(ctx context.Context, request events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {

	var res *events.APIGatewayProxyResponse

	fmt.Println("Estoy empezando a Ejecutar Lambda")

	awsgo.InicializoAWS()

	if !ValidoParametros() {

		res = &events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       "Error en las variables de Entorno !!!!",
			Headers: map[string]string{
				"Content-type": "application/json",
			},
		}

	}
	return res, nil
}

func ValidoParametros() bool {

	_, traeParametro := os.LookupEnv("Secretname")

	if !traeParametro {
		fmt.Println("No viene SecretManager!!")
		return traeParametro
	}
	_, traeParametro = os.LookupEnv("Bucketname")

	if !traeParametro {
		return traeParametro
	}

	_, traeParametro = os.LookupEnv("UrlPrefix")

	if !traeParametro {
		return traeParametro
	}

	return traeParametro
}
