package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/billosaye/subscription-tracker/config"
	"github.com/billosaye/subscription-tracker/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func GetSubscriptions(c *gin.Context) {
	var subscriptions []models.Subscription

	collection := config.DB.Collection("subscriptions")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var sub models.Subscription
		cursor.Decode(&sub)
		subscriptions = append(subscriptions, sub)
	}

	c.JSON(http.StatusOK, subscriptions)
}
