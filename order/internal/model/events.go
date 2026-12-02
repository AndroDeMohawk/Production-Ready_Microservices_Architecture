package model

import "time"

type ShipAssemblyEvent struct {
	EventUUID        string
	OrderUUID        string
	UserUUID         string
	BuildTimeSeconds int64
	AssembledAt      time.Time
}

type OrderPaidEvent struct {
	EventUUID string
	OrderUUID string
	UserUUID  string
}
