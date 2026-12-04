package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EventData struct {
	ID      primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	EventID primitive.ObjectID     `bson:"eventId" json:"eventId"`
	Data    map[string]interface{} `bson:"data" json:"data"`
	// CreatedAt es el momento en que el registro llegó por primera vez y no cambia con las actualizaciones.
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	// UpdatedAt es la última vez que cambió el contenido del registro.
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
	// Seq desempata el orden de llegada dentro de un evento (solo en cargas incrementales).
	Seq int64 `bson:"seq,omitempty" json:"seq,omitempty"`
	// RowHash permite detectar si el contenido de la fila cambió (solo en cargas incrementales).
	RowHash string `bson:"rowHash,omitempty" json:"-"`
}
