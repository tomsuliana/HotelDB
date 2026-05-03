package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tarantool/go-tarantool/v2"
)

// ============================================
// Модели данных
// ============================================

type Room struct {
	ID            int
	Number        string
	Type          string
	Floor         int
	AreaSqm       float64
	Capacity      int
	BedType       string
	HasBathroom   bool
	ViewType      string
	PricePerNight float64
	Status        string
	Notes         string
	CreatedAt     string
	UpdatedAt     string
}

type Guest struct {
	ID               int
	LastName         string
	FirstName        string
	MiddleName       string
	PassportSeries   string
	PassportNumber   string
	PassportIssuedBy string
	PassportDate     string
	BirthDate        string
	Phone            string
	Email            string
	City             string
	Address          string
	Notes            string
	CreatedAt        string
}

type Booking struct {
	ID              int
	GuestID         int
	RoomID          int
	BookingNumber   string
	CheckInDate     string
	CheckOutDate    string
	AdultsCount     int
	ChildrenCount   int
	TotalNights     int
	BasePrice       float64
	DiscountPercent float64
	DiscountReason  string
	FinalPrice      float64
	Status          string
	PaymentStatus   string
	PaymentMethod   string
	BookingSource   string
	Comment         string
	CreatedAt       string
	ExpiresAt       string
}

type Stay struct {
	ID                     int
	BookingID              int
	ActualCheckIn          string
	ActualCheckOut         string
	AdditionalServices     string
	AdditionalServicesCost float64
	FinalTotal             float64
	StaffNotes             string
}

type DashboardData struct {
	TotalRooms       int
	FreeRooms        int
	BusyRooms        int
	MaintenanceRooms int
	TodayIncome      float64
	TodayCheckins    int
	TodayCheckouts   int
	ActiveBookings   int
}

// ============================================
// Глобальные переменные
// ============================================

var conn *tarantool.Connection
var templates *template.Template

// ============================================
// Подключение к Tarantool
// ============================================

func connectTarantool() error {
	ctx := context.Background()
	dialer := tarantool.NetDialer{
		Address: "127.0.0.1:3301",
		User:    "guest",
	}

	var err error
	conn, err = tarantool.Connect(ctx, dialer, tarantool.Opts{})
	if err != nil {
		return err
	}
	fmt.Println("✅ Подключено к Tarantool!")
	return nil
}

// ============================================
// Вспомогательные функции
// ============================================

// func toInt(v interface{}) int {
// 	switch val := v.(type) {
// 	case int:
// 		return val
// 	case int8:
// 		return int(val)
// 	case int16:
// 		return int(val)
// 	case int32:
// 		return int(val)
// 	case int64:
// 		return int(val)
// 	case uint:
// 		return int(val)
// 	case uint8:
// 		return int(val)
// 	case uint16:
// 		return int(val)
// 	case uint32:
// 		return int(val)
// 	case uint64:
// 		return int(val)
// 	default:
// 		return 0
// 	}
// }

// func toFloat64(v interface{}) float64 {
// 	switch val := v.(type) {
// 	case float64:
// 		return val
// 	case float32:
// 		return float64(val)
// 	case int:
// 		return float64(val)
// 	case int8:
// 		return float64(val)
// 	case int16:
// 		return float64(val)
// 	case int32:
// 		return float64(val)
// 	case int64:
// 		return float64(val)
// 	case uint:
// 		return float64(val)
// 	case uint8:
// 		return float64(val)
// 	case uint16:
// 		return float64(val)
// 	case uint32:
// 		return float64(val)
// 	case uint64:
// 		return float64(val)
// 	default:
// 		return 0
// 	}
// }

func toInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case int8:
		return int(val)
	case int16:
		return int(val)
	case int32:
		return int(val)
	case int64:
		return int(val)
	case uint:
		return int(val)
	case uint8:
		return int(val)
	case uint16:
		return int(val)
	case uint32:
		return int(val)
	case uint64:
		return int(val)
	case string:
		// Строка из формы
		i, err := strconv.Atoi(val)
		if err != nil {
			return 0
		}
		return i
	default:
		fmt.Printf("toInt: неизвестный тип %T, значение %v\n", v, v)
		return 0
	}
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int8:
		return float64(val)
	case int16:
		return float64(val)
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case uint:
		return float64(val)
	case uint8:
		return float64(val)
	case uint16:
		return float64(val)
	case uint32:
		return float64(val)
	case uint64:
		return float64(val)
	case string:
		// Строка из формы
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return 0
		}
		return f
	default:
		fmt.Printf("toFloat64: неизвестный тип %T, значение %v\n", v, v)
		return 0
	}
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	return v.(string)
}

// ============================================
// CRUD для номеров
// ============================================

func getAllRooms() ([]Room, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(512).
			Index("primary").
			Iterator(tarantool.IterAll),
	).Get()
	if err != nil {
		return nil, err
	}

	var rooms []Room
	for _, tuple := range resp {
		data := tuple.([]interface{})
		rooms = append(rooms, Room{
			ID:            toInt(data[0]),
			Number:        toString(data[1]),
			Type:          toString(data[2]),
			Floor:         toInt(data[3]),
			AreaSqm:       toFloat64(data[4]),
			Capacity:      toInt(data[5]),
			BedType:       toString(data[6]),
			HasBathroom:   data[7].(bool),
			ViewType:      toString(data[8]),
			PricePerNight: toFloat64(data[9]),
			Status:        toString(data[10]),
			Notes:         toString(data[11]),
			CreatedAt:     toString(data[12]),
			UpdatedAt:     toString(data[13]),
		})
	}
	return rooms, nil
}

func getRoomByID(id int) (*Room, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(512).
			Index("primary").
			Key([]interface{}{uint64(id)}),
	).Get()
	if err != nil {
		return nil, err
	}
	if len(resp) == 0 {
		return nil, nil
	}
	data := resp[0].([]interface{})
	return &Room{
		ID:            toInt(data[0]),
		Number:        toString(data[1]),
		Type:          toString(data[2]),
		Floor:         toInt(data[3]),
		AreaSqm:       toFloat64(data[4]),
		Capacity:      toInt(data[5]),
		BedType:       toString(data[6]),
		HasBathroom:   data[7].(bool),
		ViewType:      toString(data[8]),
		PricePerNight: toFloat64(data[9]),
		Status:        toString(data[10]),
		Notes:         toString(data[11]),
		CreatedAt:     toString(data[12]),
		UpdatedAt:     toString(data[13]),
	}, nil
}

func createRoom(room Room) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	// Получаем максимальный ID
	resp, err := conn.Do(
		tarantool.NewSelectRequest(512).
			Index("primary").
			Iterator(tarantool.IterAll),
	).Get()
	if err != nil {
		return err
	}

	// Находим максимальный ID
	maxID := 0
	for _, tuple := range resp {
		data := tuple.([]interface{})
		id := toInt(data[0])
		if id > maxID {
			maxID = id
		}
	}
	nextID := maxID + 1

	_, err = conn.Do(
		tarantool.NewInsertRequest(512).
			Tuple([]interface{}{
				uint64(nextID),        // 1: id
				room.Number,           // 2: number
				room.Type,             // 3: type
				uint64(room.Floor),    // 4: floor
				room.AreaSqm,          // 5: area_sqm
				uint64(room.Capacity), // 6: capacity
				room.BedType,          // 7: bed_type
				room.HasBathroom,      // 8: has_bathroom
				room.ViewType,         // 9: view_type
				room.PricePerNight,    // 10: price_per_night
				room.Status,           // 11: status
				room.Notes,            // 12: notes
				now,                   // 13: created_at
				now,                   // 14: updated_at
			}),
	).Get()
	return err
}

func updateRoom(room Room) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	bathroomValue := 0
	if room.HasBathroom {
		bathroomValue = 1
	}

	luaScript := `
        -- Печать всех аргументов для отладки
        print("=== ARGS ===")
        for i = 1, select('#', ...) do
            print(i, select(i, ...))
        end
        
        local args = {...}
        local room_id = args[1]
        local number = args[2]
        local room_type = args[3]
        local floor = args[4]
        local area_sqm = args[5]
        local capacity = args[6]
        local bed_type = args[7]
        local has_bathroom = args[8]
        local view_type = args[9]
        local price = args[10]
        local status = args[11]
        local notes = args[12]
        local updated_at = args[13]
        
        print("room_id:", room_id)
        print("number:", number)
        print("room_type:", room_type)
        print("floor:", floor)
        print("price:", price)
        
        local is_bathroom = has_bathroom == 1
        
        local result = box.space.rooms:update(room_id, {
            {'=', 2, tostring(number)},
            {'=', 3, tostring(room_type)},
            {'=', 4, floor},
            {'=', 5, area_sqm},
            {'=', 6, capacity},
            {'=', 7, tostring(bed_type)},
            {'=', 8, is_bathroom},
            {'=', 9, tostring(view_type)},
            {'=', 10, price},
            {'=', 11, tostring(status)},
            {'=', 12, tostring(notes)},
            {'=', 14, tostring(updated_at)},
        })
        
        print("Update result:", result)
        
        return true
    `

	_, err := conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{
				uint64(room.ID),
				room.Number,
				room.Type,
				uint64(room.Floor),
				room.AreaSqm,
				uint64(room.Capacity),
				room.BedType,
				bathroomValue,
				room.ViewType,
				room.PricePerNight,
				room.Status,
				room.Notes,
				now,
			}),
	).Get()
	return err
}

func deleteRoom(id int) error {
	fmt.Printf("Deleting room with ID: %d\n", id)

	_, err := conn.Do(
		tarantool.NewDeleteRequest(512).
			Key([]interface{}{uint64(id)}),
	).Get()

	if err != nil {
		fmt.Printf("Delete error: %v\n", err)
		return err
	}

	fmt.Printf("Room %d deleted successfully\n", id)
	return nil
}

// ============================================
// CRUD для гостей
// ============================================

func getAllGuests() ([]Guest, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(513).
			Index("primary").
			Iterator(tarantool.IterAll),
	).Get()
	if err != nil {
		return nil, err
	}

	var guests []Guest
	for _, tuple := range resp {
		data := tuple.([]interface{})
		guests = append(guests, Guest{
			ID:               toInt(data[0]),
			LastName:         toString(data[1]),
			FirstName:        toString(data[2]),
			MiddleName:       toString(data[3]),
			PassportSeries:   toString(data[4]),
			PassportNumber:   toString(data[5]),
			PassportIssuedBy: toString(data[6]),
			PassportDate:     toString(data[7]),
			BirthDate:        toString(data[8]),
			Phone:            toString(data[9]),
			Email:            toString(data[10]),
			City:             toString(data[11]),
			Address:          toString(data[12]),
			Notes:            toString(data[13]),
			CreatedAt:        toString(data[14]),
		})
	}
	return guests, nil
}

func searchGuests(query string) ([]Guest, error) {
	allGuests, err := getAllGuests()
	if err != nil {
		return nil, err
	}

	var result []Guest
	query = strings.ToLower(query)
	for _, g := range allGuests {
		if strings.Contains(strings.ToLower(g.LastName), query) ||
			strings.Contains(g.Phone, query) ||
			strings.Contains(g.PassportNumber, query) {
			result = append(result, g)
		}
	}
	return result, nil
}

func createGuest(guest Guest) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	// Получаем все записи
	resp, err := conn.Do(
		tarantool.NewSelectRequest(513).
			Index("primary").
			Iterator(tarantool.IterAll),
	).Get()
	if err != nil {
		return err
	}

	// Находим максимальный ID
	maxID := 0
	for _, tuple := range resp {
		data := tuple.([]interface{})
		id := toInt(data[0])
		if id > maxID {
			maxID = id
		}
	}
	nextID := maxID + 1

	_, err = conn.Do(
		tarantool.NewInsertRequest(513).
			Tuple([]interface{}{
				uint64(nextID),
				guest.LastName, guest.FirstName,
				guest.MiddleName, guest.PassportSeries, guest.PassportNumber,
				guest.PassportIssuedBy, guest.PassportDate, guest.BirthDate,
				guest.Phone, guest.Email, guest.City, guest.Address,
				guest.Notes, now,
			}),
	).Get()
	return err
}

func updateGuest(guest Guest) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	luaScript := `
        local args = {...}
        local id = args[1]
        local last_name = args[2]
        local first_name = args[3]
        local middle_name = args[4]
        local passport_series = args[5]
        local passport_number = args[6]
        local passport_issued_by = args[7]
        local passport_date = args[8]
        local birth_date = args[9]
        local phone = args[10]
        local email = args[11]
        local city = args[12]
        local address = args[13]
        local notes = args[14]
        local created_at = args[15]
        
        box.space.guests:replace{
            id, last_name, first_name, middle_name,
            passport_series, passport_number, passport_issued_by,
            passport_date, birth_date, phone, email, city,
            address, notes, created_at
        }
        
        return true
    `

	// Получаем существующий created_at
	getCreatedAt := `
        local id = ...
        local guest = box.space.guests:select(id)
        if guest[1] then
            return guest[1][14]
        end
        return os.date('%Y-%m-%d %H:%M:%S')
    `

	resp, _ := conn.Do(
		tarantool.NewEvalRequest(getCreatedAt).
			Args([]interface{}{uint64(guest.ID)}),
	).Get()

	createdAt := now
	if len(resp) > 0 && resp[0] != nil {
		createdAt = toString(resp[0])
	}

	_, err := conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{
				uint64(guest.ID),
				guest.LastName,
				guest.FirstName,
				guest.MiddleName,
				guest.PassportSeries,
				guest.PassportNumber,
				guest.PassportIssuedBy,
				guest.PassportDate,
				guest.BirthDate,
				guest.Phone,
				guest.Email,
				guest.City,
				guest.Address,
				guest.Notes,
				createdAt, // сохраняем оригинальную дату создания
			}),
	).Get()
	return err
}

// ============================================
// HTTP Handlers
// ============================================

func indexHandler(w http.ResponseWriter, r *http.Request) {
	rooms, _ := getAllRooms()
	guests, _ := getAllGuests()

	freeRooms := 0
	busyRooms := 0
	maintenanceRooms := 0

	for _, room := range rooms {
		switch room.Status {
		case "свободен":
			freeRooms++
		case "занят":
			busyRooms++
		case "ремонт", "уборка":
			maintenanceRooms++
		}
	}

	data := DashboardData{
		TotalRooms:       len(rooms),
		FreeRooms:        freeRooms,
		BusyRooms:        busyRooms,
		MaintenanceRooms: maintenanceRooms,
		TodayIncome:      0,
		TodayCheckins:    0,
		TodayCheckouts:   0,
		ActiveBookings:   0,
	}

	_ = guests

	templates.ExecuteTemplate(w, "index.html", data)
}

func roomsHandler(w http.ResponseWriter, r *http.Request) {
	rooms, err := getAllRooms()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	templates.ExecuteTemplate(w, "rooms.html", rooms)
}

func roomFormHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	var room *Room
	var err error

	if idStr != "" {
		id, _ := strconv.Atoi(idStr)
		room, err = getRoomByID(id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}

	if r.Method == "POST" {
		fmt.Println("=== POST /rooms/form ===")
		fmt.Println("Number:", r.FormValue("number"))
		fmt.Println("Type:", r.FormValue("type"))
		fmt.Println("Floor:", r.FormValue("floor"))
		fmt.Println("AreaSqm:", r.FormValue("area_sqm"))
		fmt.Println("Capacity:", r.FormValue("capacity"))
		fmt.Println("BedType:", r.FormValue("bed_type"))
		fmt.Println("HasBathroom:", r.FormValue("has_bathroom"))
		fmt.Println("ViewType:", r.FormValue("view_type"))
		fmt.Println("PricePerNight:", r.FormValue("price_per_night"))
		fmt.Println("Status:", r.FormValue("status"))
		fmt.Println("Notes:", r.FormValue("notes"))

		room = &Room{
			Number:        r.FormValue("number"),
			Type:          r.FormValue("type"),
			Floor:         toInt(r.FormValue("floor")),
			AreaSqm:       toFloat64(r.FormValue("area_sqm")),
			Capacity:      toInt(r.FormValue("capacity")),
			BedType:       r.FormValue("bed_type"),
			HasBathroom:   r.FormValue("has_bathroom") == "on",
			ViewType:      r.FormValue("view_type"),
			PricePerNight: toFloat64(r.FormValue("price_per_night")),
			Status:        r.FormValue("status"),
			Notes:         r.FormValue("notes"),
		}

		if idStr != "" {
			room.ID, _ = strconv.Atoi(idStr)
			err = updateRoom(*room)
		} else {
			err = createRoom(*room)
		}

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		http.Redirect(w, r, "/rooms", 302)
		return
	}

	log.Println("Executing template: room_form.html")

	err = templates.ExecuteTemplate(w, "room_form.html", room)
	if err != nil {
		log.Println("Template error:", err)
		http.Error(w, err.Error(), 500)
		return
	}
}

func roomsDeleteHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", 400)
		return
	}

	err = deleteRoom(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/rooms", 302)
}

func guestsHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	var guests []Guest
	var err error

	if search != "" {
		guests, err = searchGuests(search)
	} else {
		guests, err = getAllGuests()
	}

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	data := struct {
		Guests []Guest
		Search string
	}{
		Guests: guests,
		Search: search,
	}

	templates.ExecuteTemplate(w, "guests.html", data)
}

func guestFormHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	var guest *Guest

	if idStr != "" {
		id, _ := strconv.Atoi(idStr)
		// Получаем гостя по ID
		allGuests, _ := getAllGuests()
		for _, g := range allGuests {
			if g.ID == id {
				guest = &g
				break
			}
		}
	}

	if r.Method == "POST" {
		guest = &Guest{
			LastName:         r.FormValue("last_name"),
			FirstName:        r.FormValue("first_name"),
			MiddleName:       r.FormValue("middle_name"),
			PassportSeries:   r.FormValue("passport_series"),
			PassportNumber:   r.FormValue("passport_number"),
			PassportIssuedBy: r.FormValue("passport_issued_by"),
			PassportDate:     r.FormValue("passport_date"),
			BirthDate:        r.FormValue("birth_date"),
			Phone:            r.FormValue("phone"),
			Email:            r.FormValue("email"),
			City:             r.FormValue("city"),
			Address:          r.FormValue("address"),
			Notes:            r.FormValue("notes"),
		}

		if idStr != "" {
			guest.ID, _ = strconv.Atoi(idStr)
			err := updateGuest(*guest)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		} else {
			err := createGuest(*guest)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		}
		http.Redirect(w, r, "/guests", 302)
		return
	}

	templates.ExecuteTemplate(w, "guest_form.html", guest)
}

func guestsDeleteHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", 400)
		return
	}

	err = deleteGuest(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/guests", 302)
}

func deleteGuest(id int) error {
	_, err := conn.Do(
		tarantool.NewDeleteRequest(513). // space ID для guests
							Key([]interface{}{uint64(id)}),
	).Get()
	return err
}

// ---- Бронирования

func getAllBookings() ([]Booking, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(514). // space ID для bookings
							Index("primary").
							Iterator(tarantool.IterAll),
	).Get()
	if err != nil {
		return nil, err
	}

	var bookings []Booking
	for _, tuple := range resp {
		data := tuple.([]interface{})
		bookings = append(bookings, Booking{
			ID:              toInt(data[0]),
			GuestID:         toInt(data[1]),
			RoomID:          toInt(data[2]),
			BookingNumber:   toString(data[3]),
			CheckInDate:     toString(data[4]),
			CheckOutDate:    toString(data[5]),
			AdultsCount:     toInt(data[6]),
			ChildrenCount:   toInt(data[7]),
			TotalNights:     toInt(data[8]),
			BasePrice:       toFloat64(data[9]),
			DiscountPercent: toFloat64(data[10]),
			DiscountReason:  toString(data[11]),
			FinalPrice:      toFloat64(data[12]),
			Status:          toString(data[13]),
			PaymentStatus:   toString(data[14]),
			PaymentMethod:   toString(data[15]),
			BookingSource:   toString(data[16]),
			Comment:         toString(data[17]),
			CreatedAt:       toString(data[18]),
			ExpiresAt:       toString(data[19]),
		})
	}
	return bookings, nil
}

func createBooking(booking Booking) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	// Генерация номера бронирования
	bookingNumber := fmt.Sprintf("B-%s-%d",
		time.Now().Format("20060102150405"),
		time.Now().UnixNano()%1000)

	// Получаем следующий ID
	resp, _ := conn.Do(
		tarantool.NewSelectRequest(514).
			Index("primary").
			Iterator(tarantool.IterAll),
	).Get()
	nextID := len(resp) + 1

	_, err := conn.Do(
		tarantool.NewInsertRequest(514).
			Tuple([]interface{}{
				uint64(nextID),
				uint64(booking.GuestID),
				uint64(booking.RoomID),
				bookingNumber,
				booking.CheckInDate,
				booking.CheckOutDate,
				uint64(booking.AdultsCount),
				uint64(booking.ChildrenCount),
				uint64(booking.TotalNights),
				booking.BasePrice,
				booking.DiscountPercent,
				booking.DiscountReason,
				booking.FinalPrice,
				booking.Status,
				booking.PaymentStatus,
				booking.PaymentMethod,
				booking.BookingSource,
				booking.Comment,
				now,
				"", // expires_at
			}),
	).Get()
	return err
}

func getAvailableRooms(checkIn, checkOut string) ([]Room, error) {
	allRooms, err := getAllRooms()
	if err != nil {
		return nil, err
	}

	allBookings, err := getAllBookings()
	if err != nil {
		return nil, err
	}

	// Множество занятых номеров
	busyRooms := make(map[int]bool)

	for _, booking := range allBookings {
		// Проверяем бронирования, которые ДЕЙСТВИТЕЛЬНО занимают номер
		// Это статусы: "подтверждено" (после подтверждения отелем) и "заселён" (гость в номере)
		if booking.Status == "подтверждено" || booking.Status == "заселён" {
			// Проверяем пересечение дат
			if booking.CheckInDate < checkOut && booking.CheckOutDate > checkIn {
				busyRooms[booking.RoomID] = true
				fmt.Printf("Room %d is busy on %s - %s (status: %s)\n",
					booking.RoomID, booking.CheckInDate, booking.CheckOutDate, booking.Status)
			}
		}
	}

	// Также проверяем статус номера в таблице rooms
	var available []Room
	for _, room := range allRooms {
		if !busyRooms[room.ID] && room.Status != "занят" && room.Status != "ремонт" {
			available = append(available, room)
		}
	}

	fmt.Printf("Found %d available rooms for dates %s - %s\n", len(available), checkIn, checkOut)
	return available, nil
}

func bookingsHandler(w http.ResponseWriter, r *http.Request) {
	bookings, err := getAllBookings()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Получаем данные гостей и номеров для отображения
	guests, _ := getAllGuests()
	rooms, _ := getAllRooms()

	// Создаём карты для быстрого доступа
	guestMap := make(map[int]Guest)
	for _, g := range guests {
		guestMap[g.ID] = g
	}

	roomMap := make(map[int]Room)
	for _, r := range rooms {
		roomMap[r.ID] = r
	}

	data := struct {
		Bookings []Booking
		GuestMap map[int]Guest
		RoomMap  map[int]Room
	}{
		Bookings: bookings,
		GuestMap: guestMap,
		RoomMap:  roomMap,
	}

	templates.ExecuteTemplate(w, "bookings.html", data)
}

func bookingFormHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		r.ParseForm()

		// Получаем данные из формы
		checkIn := r.FormValue("check_in")
		checkOut := r.FormValue("check_out")
		roomID, _ := strconv.Atoi(r.FormValue("room_id"))
		guestOption := r.FormValue("guest_option")

		var guestID int

		// Если выбран новый гость
		if guestOption == "new" {
			// Создаём нового гостя
			newGuest := Guest{
				LastName:         r.FormValue("new_last_name"),
				FirstName:        r.FormValue("new_first_name"),
				MiddleName:       r.FormValue("new_middle_name"),
				PassportSeries:   r.FormValue("new_passport_series"),
				PassportNumber:   r.FormValue("new_passport_number"),
				PassportIssuedBy: r.FormValue("new_passport_issued_by"),
				PassportDate:     r.FormValue("new_passport_date"),
				BirthDate:        r.FormValue("new_birth_date"),
				Phone:            r.FormValue("new_phone"),
				Email:            r.FormValue("new_email"),
				City:             r.FormValue("new_city"),
				Address:          r.FormValue("new_address"),
				Notes:            r.FormValue("new_notes"),
			}

			err := createGuest(newGuest)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}

			// Получаем последнего созданного гостя
			guests, _ := getAllGuests()
			if len(guests) > 0 {
				guestID = guests[len(guests)-1].ID
			}
		} else {
			guestID, _ = strconv.Atoi(guestOption)
		}

		if guestID == 0 {
			http.Error(w, "Guest not selected", 400)
			return
		}

		// Получаем информацию о номере
		room, err := getRoomByID(roomID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		// Рассчитываем количество ночей и стоимость
		totalNights := calculateNights(checkIn, checkOut)
		basePrice := room.PricePerNight * float64(totalNights)
		finalPrice := basePrice

		// Генерируем номер бронирования
		bookingNumber := fmt.Sprintf("B-%s-%d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)

		now := time.Now().Format("2006-01-02 15:04:05")

		// Получаем следующий ID
		resp, _ := conn.Do(
			tarantool.NewSelectRequest(514).
				Index("primary").
				Iterator(tarantool.IterAll),
		).Get()
		nextID := len(resp) + 1

		// Создаём бронирование
		_, err = conn.Do(
			tarantool.NewInsertRequest(514).
				Tuple([]interface{}{
					uint64(nextID),
					uint64(guestID),
					uint64(roomID),
					bookingNumber,
					checkIn,
					checkOut,
					1, // adults_count
					0, // children_count
					uint64(totalNights),
					basePrice,
					0.0, // discount_percent
					"",  // discount_reason
					finalPrice,
					"новое",       // status
					"не оплачено", // payment_status
					"",            // payment_method
					"сайт",        // booking_source
					"",            // comment
					now,           // created_at
					"",            // expires_at
				}),
		).Get()

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		// Перенаправляем на список бронирований
		http.Redirect(w, r, "/bookings", 302)
		return
	}

	// GET - показываем форму
	step := r.URL.Query().Get("step")
	checkIn := r.URL.Query().Get("check_in")
	checkOut := r.URL.Query().Get("check_out")
	roomID := r.URL.Query().Get("room_id")

	data := map[string]interface{}{
		"Step": "dates",
	}

	if step == "rooms" && checkIn != "" && checkOut != "" {
		availableRooms, err := getAvailableRooms(checkIn, checkOut)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data["Step"] = "rooms"
		data["CheckIn"] = checkIn
		data["CheckOut"] = checkOut
		data["AvailableRooms"] = availableRooms
	} else if step == "guest" && checkIn != "" && checkOut != "" && roomID != "" {
		guests, err := getAllGuests()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data["Step"] = "guest"
		data["CheckIn"] = checkIn
		data["CheckOut"] = checkOut
		data["RoomID"] = roomID
		data["Guests"] = guests
	}

	templates.ExecuteTemplate(w, "booking_form.html", data)
}

func calculateNights(checkIn, checkOut string) int {
	// Формат дат: YYYY-MM-DD
	layout := "2006-01-02"

	in, err := time.Parse(layout, checkIn)
	if err != nil {
		return 0
	}

	out, err := time.Parse(layout, checkOut)
	if err != nil {
		return 0
	}

	nights := int(out.Sub(in).Hours() / 24)
	if nights < 0 {
		return 0
	}
	return nights
}

func cancelBooking(id int) error {
	luaScript := `
        local booking_id = ...
        box.space.bookings:update(booking_id, {
            {'=', 14, 'отменено'},  -- status = 'отменено'
        })
        return true
    `

	_, err := conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{uint64(id)}),
	).Get()
	return err
}

func bookingsCancelHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	id, _ := strconv.Atoi(idStr)
	err := cancelBooking(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/bookings", 302)
}

func getBookingByID(id int) (*Booking, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(514).
			Index("primary").
			Key([]interface{}{uint64(id)}),
	).Get()
	if err != nil {
		return nil, err
	}
	if len(resp) == 0 {
		return nil, nil
	}
	data := resp[0].([]interface{})
	return &Booking{
		ID:              toInt(data[0]),
		GuestID:         toInt(data[1]),
		RoomID:          toInt(data[2]),
		BookingNumber:   toString(data[3]),
		CheckInDate:     toString(data[4]),
		CheckOutDate:    toString(data[5]),
		AdultsCount:     toInt(data[6]),
		ChildrenCount:   toInt(data[7]),
		TotalNights:     toInt(data[8]),
		BasePrice:       toFloat64(data[9]),
		DiscountPercent: toFloat64(data[10]),
		DiscountReason:  toString(data[11]),
		FinalPrice:      toFloat64(data[12]),
		Status:          toString(data[13]),
		PaymentStatus:   toString(data[14]),
		PaymentMethod:   toString(data[15]),
		BookingSource:   toString(data[16]),
		Comment:         toString(data[17]),
		CreatedAt:       toString(data[18]),
		ExpiresAt:       toString(data[19]),
	}, nil
}

func updateBooking(booking Booking) error {
	luaScript := `
        local args = {...}
        local id = args[1]
        local check_in = args[2]
        local check_out = args[3]
        local adults = args[4]
        local children = args[5]
        local discount_percent = args[6]
        local discount_reason = args[7]
        local final_price = args[8]
        local status = args[9]
        local payment_status = args[10]
        local payment_method = args[11]
        local comment = args[12]
        
        box.space.bookings:update(id, {
            {'=', 5, check_in},
            {'=', 6, check_out},
            {'=', 7, adults},
            {'=', 8, children},
            {'=', 11, discount_percent},
            {'=', 12, discount_reason},
            {'=', 13, final_price},
            {'=', 14, status},
            {'=', 15, payment_status},
            {'=', 16, payment_method},
            {'=', 18, comment},
        })
        
        return true
    `

	_, err := conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{
				uint64(booking.ID),
				booking.CheckInDate,
				booking.CheckOutDate,
				uint64(booking.AdultsCount),
				uint64(booking.ChildrenCount),
				booking.DiscountPercent,
				booking.DiscountReason,
				booking.FinalPrice,
				booking.Status,
				booking.PaymentStatus,
				booking.PaymentMethod,
				booking.Comment,
			}),
	).Get()
	return err
}

func bookingEditHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	id, _ := strconv.Atoi(idStr)

	if r.Method == "POST" {
		// Обновление
		r.ParseForm()

		checkIn := r.FormValue("check_in_date")
		checkOut := r.FormValue("check_out_date")
		adults, _ := strconv.Atoi(r.FormValue("adults_count"))
		children, _ := strconv.Atoi(r.FormValue("children_count"))
		discountPercent, _ := strconv.ParseFloat(r.FormValue("discount_percent"), 64)
		discountReason := r.FormValue("discount_reason")
		status := r.FormValue("status")
		paymentStatus := r.FormValue("payment_status")
		paymentMethod := r.FormValue("payment_method")
		comment := r.FormValue("comment")

		// Получаем существующее бронирование
		booking, _ := getBookingByID(id)
		if booking == nil {
			http.Error(w, "Booking not found", 404)
			return
		}

		// Пересчитываем стоимость
		totalNights := calculateNights(checkIn, checkOut)
		room, _ := getRoomByID(booking.RoomID)
		basePrice := room.PricePerNight * float64(totalNights)
		finalPrice := basePrice * (100 - discountPercent) / 100

		updatedBooking := Booking{
			ID:              id,
			GuestID:         booking.GuestID,
			RoomID:          booking.RoomID,
			BookingNumber:   booking.BookingNumber,
			CheckInDate:     checkIn,
			CheckOutDate:    checkOut,
			AdultsCount:     adults,
			ChildrenCount:   children,
			TotalNights:     totalNights,
			BasePrice:       basePrice,
			DiscountPercent: discountPercent,
			DiscountReason:  discountReason,
			FinalPrice:      finalPrice,
			Status:          status,
			PaymentStatus:   paymentStatus,
			PaymentMethod:   paymentMethod,
			Comment:         comment,
			CreatedAt:       booking.CreatedAt,
		}

		err := updateBooking(updatedBooking)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		http.Redirect(w, r, "/bookings", 302)
		return
	}

	// GET - показываем форму редактирования
	booking, err := getBookingByID(id)
	if err != nil || booking == nil {
		http.Error(w, "Booking not found", 404)
		return
	}

	room, _ := getRoomByID(booking.RoomID)
	guest, _ := getGuestByID(booking.GuestID)

	data := struct {
		Booking Booking
		Room    Room
		Guest   Guest
	}{
		Booking: *booking,
		Room:    *room,
		Guest:   *guest,
	}

	templates.ExecuteTemplate(w, "booking_edit.html", data)
}

func getGuestByID(id int) (*Guest, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(513).
			Index("primary").
			Key([]interface{}{uint64(id)}),
	).Get()
	if err != nil {
		return nil, err
	}
	if len(resp) == 0 {
		return nil, nil
	}
	data := resp[0].([]interface{})
	return &Guest{
		ID:               toInt(data[0]),
		LastName:         toString(data[1]),
		FirstName:        toString(data[2]),
		MiddleName:       toString(data[3]),
		PassportSeries:   toString(data[4]),
		PassportNumber:   toString(data[5]),
		PassportIssuedBy: toString(data[6]),
		PassportDate:     toString(data[7]),
		BirthDate:        toString(data[8]),
		Phone:            toString(data[9]),
		Email:            toString(data[10]),
		City:             toString(data[11]),
		Address:          toString(data[12]),
		Notes:            toString(data[13]),
		CreatedAt:        toString(data[14]),
	}, nil
}

func checkinBooking(bookingID int) error {
	// Получаем бронирование
	booking, err := getBookingByID(bookingID)
	if err != nil || booking == nil {
		return fmt.Errorf("booking not found")
	}

	// Проверка: можно заселить только "подтверждённое" бронирование
	if booking.Status != "подтверждено" {
		return fmt.Errorf("можно заселить только подтверждённое бронирование (текущий статус: %s)", booking.Status)
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	// Обновляем статус бронирования на "заселён"
	_, err = conn.Do(
		tarantool.NewEvalRequest(`
            local booking_id = ...
            box.space.bookings:update(booking_id, {
                {'=', 14, 'заселён'},
            })
            return true
        `).Args([]interface{}{uint64(bookingID)}),
	).Get()
	if err != nil {
		return err
	}

	// Обновляем статус номера на "занят"
	_, err = conn.Do(
		tarantool.NewEvalRequest(`
            local room_id = ...
            box.space.rooms:update(room_id, {
                {'=', 11, 'занят'},
                {'=', 14, os.date('%Y-%m-%d %H:%M:%S')},
            })
            return true
        `).Args([]interface{}{uint64(booking.RoomID)}),
	).Get()
	if err != nil {
		return err
	}

	// Создаём запись в stays
	// Получаем следующий ID
	resp, _ := conn.Do(
		tarantool.NewSelectRequest(515). // space ID для stays
							Index("primary").
							Iterator(tarantool.IterAll),
	).Get()
	nextID := len(resp) + 1

	_, err = conn.Do(
		tarantool.NewInsertRequest(515).
			Tuple([]interface{}{
				uint64(nextID),
				uint64(bookingID),
				now,                // actual_check_in
				"",                 // actual_check_out
				"",                 // additional_services
				0,                  // additional_services_cost
				booking.FinalPrice, // final_total
				"",                 // staff_notes
			}),
	).Get()
	return err
}

func checkinHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", 400)
		return
	}

	err = checkinBooking(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/bookings", 302)
}

func checkinsHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем все бронирования со статусом "заселён"
	allBookings, err := getAllBookings()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rooms, _ := getAllRooms()
	guests, _ := getAllGuests()

	roomMap := make(map[int]Room)
	for _, r := range rooms {
		roomMap[r.ID] = r
	}

	guestMap := make(map[int]Guest)
	for _, g := range guests {
		guestMap[g.ID] = g
	}

	type ActiveBooking struct {
		ID            int
		BookingNumber string
		GuestName     string
		RoomNumber    string
		RoomType      string
		CheckInDate   string
		CheckOutDate  string
	}

	var active []ActiveBooking
	for _, b := range allBookings {
		// Показываем бронирования со статусом "заселён"
		if b.Status == "заселён" {
			guest := guestMap[b.GuestID]
			room := roomMap[b.RoomID]
			active = append(active, ActiveBooking{
				ID:            b.ID,
				BookingNumber: b.BookingNumber,
				GuestName:     guest.LastName + " " + guest.FirstName,
				RoomNumber:    room.Number,
				RoomType:      room.Type,
				CheckInDate:   b.CheckInDate,
				CheckOutDate:  b.CheckOutDate,
			})
		}
	}

	log.Printf("Active checkins (status='заселён'): %d", len(active))

	templates.ExecuteTemplate(w, "checkins.html", active)
}

func confirmBooking(bookingID int) error {
	booking, err := getBookingByID(bookingID)
	if err != nil || booking == nil {
		return fmt.Errorf("booking not found")
	}

	// Можно подтвердить только "новое" бронирование
	if booking.Status != "новое" {
		return fmt.Errorf("можно подтвердить только новое бронирование")
	}

	_, err = conn.Do(
		tarantool.NewEvalRequest(`
            local booking_id = ...
            box.space.bookings:update(booking_id, {
                {'=', 14, 'подтверждено'},
            })
            return true
        `).Args([]interface{}{uint64(bookingID)}),
	).Get()
	return err
}

func confirmHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	id, _ := strconv.Atoi(idStr)
	err := confirmBooking(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/bookings", 302)
}

// Получить все проживания
func getAllStays() ([]Stay, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(515). // space ID для stays
							Index("primary").
							Iterator(tarantool.IterAll),
	).Get()
	if err != nil {
		return nil, err
	}

	var stays []Stay
	for _, tuple := range resp {
		data := tuple.([]interface{})
		stays = append(stays, Stay{
			ID:                     toInt(data[0]),
			BookingID:              toInt(data[1]),
			ActualCheckIn:          toString(data[2]),
			ActualCheckOut:         toString(data[3]),
			AdditionalServices:     toString(data[4]),
			AdditionalServicesCost: toFloat64(data[5]),
			FinalTotal:             toFloat64(data[6]),
			StaffNotes:             toString(data[7]),
		})
	}
	return stays, nil
}

// Получить проживание по ID бронирования
func getStayByBookingID(bookingID int) (*Stay, error) {
	resp, err := conn.Do(
		tarantool.NewSelectRequest(515).
			Index("booking_id_index").
			Key([]interface{}{uint64(bookingID)}),
	).Get()
	if err != nil {
		return nil, err
	}
	if len(resp) == 0 {
		return nil, nil
	}
	data := resp[0].([]interface{})
	return &Stay{
		ID:                     toInt(data[0]),
		BookingID:              toInt(data[1]),
		ActualCheckIn:          toString(data[2]),
		ActualCheckOut:         toString(data[3]),
		AdditionalServices:     toString(data[4]),
		AdditionalServicesCost: toFloat64(data[5]),
		FinalTotal:             toFloat64(data[6]),
		StaffNotes:             toString(data[7]),
	}, nil
}

// Обновить проживание (добавить услуги, скорректировать стоимость)
func updateStay(stay Stay) error {
	luaScript := `
        local args = {...}
        local id = args[1]
        local additional_services = args[2]
        local additional_services_cost = args[3]
        local final_total = args[4]
        local staff_notes = args[5]
        
        box.space.stays:update(id, {
            {'=', 5, additional_services},
            {'=', 6, additional_services_cost},
            {'=', 7, final_total},
            {'=', 8, staff_notes},
        })
        
        return true
    `

	_, err := conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{
				uint64(stay.ID),
				stay.AdditionalServices,
				stay.AdditionalServicesCost,
				stay.FinalTotal,
				stay.StaffNotes,
			}),
	).Get()
	return err
}

// Завершить проживание (установить actual_check_out)
func checkoutStay(bookingID int, finalTotal float64) error {
	stay, err := getStayByBookingID(bookingID)
	if err != nil || stay == nil {
		return fmt.Errorf("stay not found")
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	luaScript := `
        local stay_id = ...
        local check_out = ...
        local final_total = ...
        
        box.space.stays:update(stay_id, {
            {'=', 4, check_out},
            {'=', 7, final_total},
        })
        
        return true
    `

	_, err = conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{
				uint64(stay.ID),
				now,
				finalTotal,
			}),
	).Get()
	return err
}

func stayEditHandler(w http.ResponseWriter, r *http.Request) {
	bookingIDStr := r.URL.Query().Get("booking_id")
	if bookingIDStr == "" {
		http.Error(w, "Missing booking_id", 400)
		return
	}

	bookingID, _ := strconv.Atoi(bookingIDStr)

	if r.Method == "POST" {
		r.ParseForm()

		additionalServices := r.FormValue("additional_services")
		additionalServicesCost, _ := strconv.ParseFloat(r.FormValue("additional_services_cost"), 64)
		staffNotes := r.FormValue("staff_notes")

		// Получаем текущее проживание
		stay, err := getStayByBookingID(bookingID)
		if err != nil || stay == nil {
			http.Error(w, "Stay not found", 404)
			return
		}

		// Пересчитываем финальную стоимость
		booking, _ := getBookingByID(bookingID)
		finalTotal := booking.FinalPrice + additionalServicesCost

		stay.AdditionalServices = additionalServices
		stay.AdditionalServicesCost = additionalServicesCost
		stay.FinalTotal = finalTotal
		stay.StaffNotes = staffNotes

		err = updateStay(*stay)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		http.Redirect(w, r, "/checkins", 302)
		return
	}

	// GET — показываем форму
	stay, err := getStayByBookingID(bookingID)
	if err != nil || stay == nil {
		http.Error(w, "Stay not found", 404)
		return
	}

	booking, _ := getBookingByID(bookingID)
	guest, _ := getGuestByID(booking.GuestID)
	room, _ := getRoomByID(booking.RoomID)

	data := struct {
		Stay    Stay
		Booking Booking
		Guest   Guest
		Room    Room
	}{
		Stay:    *stay,
		Booking: *booking,
		Guest:   *guest,
		Room:    *room,
	}

	templates.ExecuteTemplate(w, "stay_edit.html", data)
}

func checkoutHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", 400)
		return
	}

	bookingID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", 400)
		return
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	luaScript := `
        -- Получаем аргументы
        local booking_id = ...
        local check_out_time = ...
        
        -- ОТЛАДКА: выводим типы аргументов
        print("booking_id type:", type(booking_id))
        print("check_out_time type:", type(check_out_time))
        print("check_out_time value:", check_out_time)
        
        local booking = box.space.bookings:get(booking_id)
        if not booking then
            error('Booking not found')
        end
        
        if booking[14] ~= 'заселён' then
            error('Можно выселить только заселённое бронирование. Текущий статус: ' .. booking[14])
        end
        
        local stay = box.space.stays.index.booking_id_index:select(booking_id)[1]
        if not stay then
            error('Stay not found for this booking')
        end
        
        local final_total = booking[13] + (stay[6] or 0)
        
        -- Обновляем бронирование
        box.space.bookings:update(booking_id, {
            {'=', 14, 'завершено'},
        })
        
        -- Обновляем номер
        -- Проверим тип room_id
        print("room_id type:", type(booking[3]))
        print("room_id value:", booking[3])
        
        box.space.rooms:update(booking[3], {
            {'=', 11, 'свободен'},
            {'=', 14, tostring(check_out_time)},  -- явно преобразуем в строку
        })
        
        -- Обновляем проживание
        box.space.stays:update(stay[1], {
            {'=', 4, tostring(check_out_time)},
            {'=', 7, final_total},
        })
        
        return {booking_id, final_total}
    `

	resp, err := conn.Do(
		tarantool.NewEvalRequest(luaScript).
			Args([]interface{}{
				uint64(bookingID),
				now, // это строка
			}),
	).Get()

	if err != nil {
		log.Printf("Checkout error: %v", err)
		http.Error(w, err.Error(), 500)
		return
	}

	log.Printf("✅ Выселение успешно: %v", resp)
	http.Redirect(w, r, "/checkins", 302)
}

func checkoutsHandler(w http.ResponseWriter, r *http.Request) {
	allBookings, err := getAllBookings()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rooms, _ := getAllRooms()
	guests, _ := getAllGuests()

	roomMap := make(map[int]Room)
	for _, r := range rooms {
		roomMap[r.ID] = r
	}

	guestMap := make(map[int]Guest)
	for _, g := range guests {
		guestMap[g.ID] = g
	}

	today := time.Now().Format("2006-01-02")
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	type DueCheckout struct {
		ID            int
		BookingNumber string
		GuestName     string
		RoomNumber    string
		CheckOutDate  string
		FinalPrice    float64
	}

	var dueCheckouts []DueCheckout
	for _, b := range allBookings {
		// Показываем заселённых, у которых дата выезда сегодня или завтра
		if b.Status == "заселён" && (b.CheckOutDate == today || b.CheckOutDate == tomorrow) {
			guest := guestMap[b.GuestID]
			room := roomMap[b.RoomID]
			dueCheckouts = append(dueCheckouts, DueCheckout{
				ID:            b.ID,
				BookingNumber: b.BookingNumber,
				GuestName:     guest.LastName + " " + guest.FirstName,
				RoomNumber:    room.Number,
				CheckOutDate:  b.CheckOutDate,
				FinalPrice:    b.FinalPrice,
			})
		}
	}

	data := struct {
		Checkouts []DueCheckout
		Today     string
		Tomorrow  string
	}{
		Checkouts: dueCheckouts,
		Today:     today,
		Tomorrow:  tomorrow,
	}

	templates.ExecuteTemplate(w, "checkouts.html", data)
}

func reportsHandler(w http.ResponseWriter, r *http.Request) {
	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")

	if dateFrom == "" {
		dateFrom = time.Now().AddDate(0, -1, 0).Format("2006-01-02")
	}
	if dateTo == "" {
		dateTo = time.Now().Format("2006-01-02")
	}

	today := time.Now().Format("2006-01-02")

	bookings, _ := getAllBookings()

	log.Printf("Today: %s", today)

	for _, b := range bookings {
		if b.CheckOutDate == today {
			log.Printf("🔍 Booking ID=%d, Status=%s, CheckOut=%s", b.ID, b.Status, b.CheckOutDate)
		}
	}

	rooms, _ := getAllRooms()

	roomMap := make(map[int]Room)
	for _, r := range rooms {
		roomMap[r.ID] = r
	}

	// 1. Доход за период
	var totalIncome float64
	var completedBookings int
	for _, b := range bookings {
		if b.Status == "завершено" && b.CheckOutDate >= dateFrom && b.CheckOutDate <= dateTo {
			totalIncome += b.FinalPrice
			completedBookings++
		}
	}

	// 2. Заезды сегодня (статус "заселён" и дата заезда = сегодня)
	var todayCheckins int
	for _, b := range bookings {
		if b.Status == "заселён" && b.CheckInDate == today {
			todayCheckins++
		}
	}

	// 3. Выезды сегодня (статус "завершено" и дата выезда = сегодня)
	var todayCheckouts int
	// Также те, кто должен выехать сегодня, но ещё не выселен
	var dueCheckouts int
	for _, b := range bookings {
		if b.Status == "завершено" && b.CheckOutDate == today {
			todayCheckouts++
		}
		if b.Status == "заселён" && b.CheckOutDate == today {
			dueCheckouts++
		}
	}

	// 4. Доход за сегодня (только завершённые с датой выезда = сегодня)
	var todayIncome float64
	for _, b := range bookings {
		if b.Status == "завершено" && b.CheckOutDate == today {
			todayIncome += b.FinalPrice
		}
	}

	// 5. Статистика по типам номеров
	typeStats := make(map[string]int)
	for _, b := range bookings {
		if b.Status == "завершено" || b.Status == "заселён" {
			room := roomMap[b.RoomID]
			typeStats[room.Type]++
		}
	}

	// 6. Загрузка по дням (последние 7 дней)
	type DailyLoad struct {
		Date    string
		Busy    int
		Total   int
		Percent float64
	}

	var dailyLoad []DailyLoad
	totalRooms := len(rooms)

	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")

		busyCount := 0
		for _, b := range bookings {
			// Учитываем только реально занятые номера
			// (заселён, подтверждён или новое с пересекающимися датами)
			if b.Status == "заселён" {
				if b.CheckInDate <= date && b.CheckOutDate > date {
					busyCount++
				}
			} else if b.Status == "подтверждено" || b.Status == "новое" {
				if b.CheckInDate <= date && b.CheckOutDate > date {
					busyCount++
				}
			}
		}

		percent := 0.0
		if totalRooms > 0 {
			percent = float64(busyCount) / float64(totalRooms) * 100
		}

		dailyLoad = append(dailyLoad, DailyLoad{
			Date:    date,
			Busy:    busyCount,
			Total:   totalRooms,
			Percent: percent,
		})
	}

	data := struct {
		DateFrom          string
		DateTo            string
		Today             string
		TotalIncome       float64
		TodayIncome       float64
		CompletedBookings int
		TodayCheckins     int
		TodayCheckouts    int
		DueCheckouts      int
		TypeStats         map[string]int
		DailyLoad         []DailyLoad
		TotalRooms        int
	}{
		DateFrom:          dateFrom,
		DateTo:            dateTo,
		Today:             today,
		TotalIncome:       totalIncome,
		TodayIncome:       todayIncome,
		CompletedBookings: completedBookings,
		TodayCheckins:     todayCheckins,
		TodayCheckouts:    todayCheckouts,
		DueCheckouts:      dueCheckouts,
		TypeStats:         typeStats,
		DailyLoad:         dailyLoad,
		TotalRooms:        totalRooms,
	}

	templates.ExecuteTemplate(w, "reports.html", data)
}

// ============================================
// Запуск сервера
// ============================================

func main() {
	// Подключение к Tarantool
	if err := connectTarantool(); err != nil {
		log.Fatal("Ошибка подключения к Tarantool:", err)
	}
	defer conn.Close()

	// Загрузка шаблонов
	templates = template.Must(template.ParseGlob("templates/*.html"))

	// Маршруты
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/rooms", roomsHandler)
	http.HandleFunc("/rooms/form", roomFormHandler)
	http.HandleFunc("/rooms/delete", roomsDeleteHandler)
	http.HandleFunc("/guests", guestsHandler)
	http.HandleFunc("/guests/form", guestFormHandler)
	http.HandleFunc("/guests/delete", guestsDeleteHandler)
	http.HandleFunc("/bookings", bookingsHandler)
	http.HandleFunc("/bookings/form", bookingFormHandler)
	http.HandleFunc("/bookings/cancel", bookingsCancelHandler)
	http.HandleFunc("/bookings/edit", bookingEditHandler)
	http.HandleFunc("/checkin", checkinHandler)
	http.HandleFunc("/checkins", checkinsHandler)
	http.HandleFunc("/confirm", confirmHandler)
	http.HandleFunc("/stay/edit", stayEditHandler)
	http.HandleFunc("/checkout", checkoutHandler)
	http.HandleFunc("/checkouts", checkoutsHandler)
	http.HandleFunc("/reports", reportsHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	fmt.Println("🌐 Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
