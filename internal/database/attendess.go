package database

import (
	"context"
	"database/sql"
	"time"
)

type AttendeeModel struct {
	Db *sql.DB
}

type Attendee struct {
	ID      int    `json:"id"`
	EventId int    `json:"eventId" binding:"required"`
	UserId  int    `json:"userId" binding:"required"`
	Status  string `json:"status" binding:"required,oneof=going interested not_going"`
}


func (m *AttendeeModel) Insert(attendee *Attendee) (*Attendee, error) {
	ctx,cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "INSERT INTO attendees (event_id, user_id) VALUES($1,$2) RETURNING id"

	err := m.Db.QueryRowContext(ctx, query, attendee.EventId, attendee.UserId).Scan(&attendee.ID)

	if err != nil {
		return nil,err
	}
	return attendee,nil
}

func (m *AttendeeModel) GetByEventAndAttendee(eventId,userId int) (*Attendee, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT id, event_id, user_id, status FROM attendees WHERE event_id = $1 AND user_id = $2"

	var attendee Attendee

	err := m.Db.QueryRowContext(ctx, query, eventId, userId).Scan(&attendee.ID, &attendee.EventId, &attendee.UserId, &attendee.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &attendee, nil
}

func (m *AttendeeModel)GetAttendeesByEvent(eventId int) ([]*User, error) {
ctx,cancel := context.WithTimeout(context.Background(), 3*time.Second)

defer cancel()

query := `SELECT u.id, u.name, u.email 
FROM users u JOIN attendees a ON u.id = a.user.id WHERE a.event_id = $1`

row,err := m.Db.QueryContext(ctx, query, eventId)
if err != nil {
	return  nil,err
}

defer row.Close()

var users []*User 

for row.Next(){
	var user User
	 err := row.Scan(&user.ID, &user.Name, &user.Email); 
	 if err != nil {
		return nil, err
	}
	users = append(users, &user)
}
return users,nil

}


func (m *AttendeeModel) Delete(userId,eventId int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "DELETE FROM attendees WHERE user_id = $1 AND event_id = $2"

	_, err := m.Db.ExecContext(ctx, query, userId, eventId)
	if err != nil {
		return err
	}
	return nil
}

func (m *AttendeeModel)  GetByAttendee(attendeeId int) ([]*Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `SELECT e.id, e.owner_id, e.title, e.description, e.date, e.location 
	FROM events e JOIN attendees a ON e.id = a.event_id WHERE a.user_id = $1`

	rows, err  := m.Db.QueryContext(ctx, query, attendeeId)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.OwnerId, &event.Title, &event.Description, &event.Date, &event.Location); err != nil {
			return nil, err
		}
		events = append(events, &event)
	}

	return events, nil
}