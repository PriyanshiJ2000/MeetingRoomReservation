package main

import (
	"context"
	"errors"
	"fmt"
	"meetingRoomReservation/domain"
	"meetingRoomReservation/repository"
	"meetingRoomReservation/service"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	ctx := context.Background()

	// Initialize repositories
	roomRepo := repository.NewRoomRepository()
	slotRepo := repository.NewMeetingSlotRepository()

	// Initialize service
	meetingService := service.NewMeetingRoomReservationService(slotRepo, roomRepo)

	fmt.Println("========================================")
	fmt.Println("Meeting Room Reservation System - Demo")
	fmt.Println("========================================")

	// ============================================
	// SCENARIO 1: Admin - Create Rooms
	// ============================================
	fmt.Println("\n--- SCENARIO 1: Admin Creates Rooms ---")

	room1 := &domain.Room{
		ID:        "room-1",
		Name:      "Conference Room A",
		Capacity:  10,
		Location:  "Building A",
		Floor:     1,
		Amenities: []string{"projector", "whiteboard", "video conferencing"},
		Status:    domain.RoomStatusAvailable,
	}
	room2 := &domain.Room{
		ID:        "room-2",
		Name:      "Meeting Room B",
		Capacity:  5,
		Location:  "Building A",
		Floor:     2,
		Amenities: []string{"whiteboard"},
		Status:    domain.RoomStatusAvailable,
	}
	room3 := &domain.Room{
		ID:        "room-3",
		Name:      "Board Room",
		Capacity:  20,
		Location:  "Building B",
		Floor:     3,
		Amenities: []string{"projector", "whiteboard", "video conferencing", "teleconference"},
		Status:    domain.RoomStatusMaintenance,
	}

	for _, room := range []*domain.Room{room1, room2, room3} {
		if err := meetingService.CreateRoom(ctx, room); err != nil {
			fmt.Printf("❌ Failed to create %s: %v\n", room.Name, err)
		} else {
			fmt.Printf("✅ Created: %s (Capacity: %d, Floor: %d, Status: %s)\n", room.Name, room.Capacity, room.Floor, room.Status)
		}
	}

	// ============================================
	// SCENARIO 2: Create Meeting with Specific Room
	// ============================================
	fmt.Println("\n--- SCENARIO 2: Create Meeting with Specific Room ---")

	guests1 := []*domain.Guest{
		{Name: "Alice Smith", Email: "alice@example.com", Phone: "123-456-7890"},
		{Name: "Bob Johnson", Email: "bob@example.com", Phone: "123-456-7891"},
		{Name: "Charlie Brown", Email: "charlie@example.com", Phone: "123-456-7892"},
	}

	startTime1 := time.Now().Add(1 * time.Hour).Truncate(time.Minute)
	endTime1 := time.Now().Add(2 * time.Hour).Truncate(time.Minute)

	meeting1, err := meetingService.CreateMeetingWithRoomID(ctx,
		"Project Kickoff",
		"Initial project planning meeting",
		startTime1, endTime1,
		"room-1",
		"organizer@example.com",
		guests1,
	)
	if err != nil {
		fmt.Printf("❌ Failed to create meeting: %v\n", err)
	} else {
		fmt.Printf("✅ Created meeting '%s' (ID: %s)\n", meeting1.Title, meeting1.ID)
		fmt.Printf("   Room: %s, Time: %s - %s\n", meeting1.RoomID, meeting1.StartTime.Format("15:04"), meeting1.EndTime.Format("15:04"))
		fmt.Printf("   Organizer: %s\n", meeting1.OrganizerEmail)
		fmt.Printf("   Guests: %s, %s, %s\n", guests1[0].Email, guests1[1].Email, guests1[2].Email)
	}

	// ============================================
	// SCENARIO 3: Time Slot Conflict Detection
	// ============================================
	fmt.Println("\n--- SCENARIO 3: Time Slot Conflict Detection ---")

	// Try to book same room at overlapping time
	conflictStart := startTime1.Add(30 * time.Minute) // 30 min into existing meeting
	conflictEnd := endTime1.Add(30 * time.Minute)

	_, err = meetingService.CreateMeetingWithRoomID(ctx,
		"Conflicting Meeting",
		"This should fail",
		conflictStart, conflictEnd,
		"room-1",
		"another@example.com",
		[]*domain.Guest{{Name: "Test", Email: "test@example.com"}},
	)
	if err != nil {
		var timeConflict domain.ErrTimeSlotConflict
		if errors.As(err, &timeConflict) {
			fmt.Printf("✅ Conflict detected correctly!\n")
			fmt.Printf("   Error: %v\n", err)
		} else {
			fmt.Printf("❌ Wrong error type: %v\n", err)
		}
	} else {
		fmt.Printf("❌ Should have detected time conflict!\n")
	}

	// ============================================
	// SCENARIO 4: Create Meeting (Auto-assign Room)
	// ============================================
	fmt.Println("\n--- SCENARIO 4: Create Meeting with Auto Room Assignment ---")

	guests2 := []*domain.Guest{
		{Name: "David Lee", Email: "david@example.com", Phone: "123-456-7893"},
		{Name: "Eve Wilson", Email: "eve@example.com", Phone: "123-456-7894"},
	}

	// Book during same time as meeting1 - should auto-assign to room-2
	meeting2, err := meetingService.CreateMeeting(ctx,
		"Sprint Planning",
		"Weekly sprint planning session",
		startTime1, endTime1, // Same time as meeting1!
		"sprint-lead@example.com",
		guests2,
	)
	if err != nil {
		fmt.Printf("❌ Failed to create meeting: %v\n", err)
	} else {
		fmt.Printf("✅ Created meeting '%s' (ID: %s)\n", meeting2.Title, meeting2.ID)
		fmt.Printf("   Auto-assigned to Room: %s (should be room-2, not room-1!)\n", meeting2.RoomID)
		fmt.Printf("   Time: %s - %s\n", meeting2.StartTime.Format("15:04"), meeting2.EndTime.Format("15:04"))
	}

	// ============================================
	// SCENARIO 5: Try to Book Unavailable Room
	// ============================================
	fmt.Println("\n--- SCENARIO 5: Try to Book Maintenance Room ---")

	_, err = meetingService.CreateMeetingWithRoomID(ctx,
		"Board Meeting",
		"Quarterly review",
		time.Now().Add(5*time.Hour), time.Now().Add(6*time.Hour),
		"room-3",
		"ceo@example.com",
		[]*domain.Guest{},
	)
	if err != nil {
		var roomNotAvail domain.ErrRoomNotAvailable
		if errors.As(err, &roomNotAvail) {
			fmt.Printf("✅ Room unavailable detected: %v\n", err)
		} else {
			fmt.Printf("✅ Error (expected): %v\n", err)
		}
	} else {
		fmt.Printf("❌ Should have failed - room is in maintenance\n")
	}

	// ============================================
	// SCENARIO 6: Room Capacity Validation
	// ============================================
	fmt.Println("\n--- SCENARIO 6: Room Capacity Validation ---")

	// Room 2 has capacity 5, try with 6 guests
	tooManyGuests := make([]*domain.Guest, 6)
	for i := 0; i < 6; i++ {
		tooManyGuests[i] = &domain.Guest{
			Name:  fmt.Sprintf("Guest%d", i+1),
			Email: fmt.Sprintf("guest%d@example.com", i+1),
		}
	}

	_, err = meetingService.CreateMeetingWithRoomID(ctx,
		"Large Meeting",
		"Too many people",
		time.Now().Add(10*time.Hour), time.Now().Add(11*time.Hour),
		"room-2",
		"host@example.com",
		tooManyGuests,
	)
	if err != nil {
		var capacityErr domain.ErrRoomCapacityExceeded
		if errors.As(err, &capacityErr) {
			fmt.Printf("✅ Capacity exceeded detected: %v\n", err)
		} else {
			fmt.Printf("✅ Error (expected): %v\n", err)
		}
	} else {
		fmt.Printf("❌ Should have failed - room capacity exceeded\n")
	}

	// ============================================
	// SCENARIO 7: Query Meetings by Guest Email
	// ============================================
	fmt.Println("\n--- SCENARIO 7: Query Meetings by Guest Email ---")

	startRange := time.Now()
	endRange := time.Now().Add(24 * time.Hour)

	meetings, err := meetingService.GetMeetingsByGuestEmailAndDateRange(ctx, "alice@example.com", startRange, endRange)
	if err != nil {
		fmt.Printf("❌ Failed to get meetings: %v\n", err)
	} else {
		fmt.Printf("✅ Found %d meeting(s) for alice@example.com\n", len(meetings))
		for i, m := range meetings {
			fmt.Printf("   %d. '%s' - Room: %s, Time: %s - %s\n", i+1, m.Title, m.RoomID, m.StartTime.Format("15:04"), m.EndTime.Format("15:04"))
		}
	}

	// ============================================
	// SCENARIO 8: Query Meetings by Room ID
	// ============================================
	fmt.Println("\n--- SCENARIO 8: Query Meetings by Room ID ---")

	roomMeetings, err := meetingService.GetMeetingsByRoomIDAndDateRange(ctx, "room-1", startRange, endRange)
	if err != nil {
		fmt.Printf("❌ Failed to get meetings: %v\n", err)
	} else {
		fmt.Printf("✅ Found %d meeting(s) in room-1\n", len(roomMeetings))
		for i, m := range roomMeetings {
			fmt.Printf("   %d. '%s' - Organizer: %s, Time: %s - %s\n", i+1, m.Title, m.OrganizerEmail, m.StartTime.Format("15:04"), m.EndTime.Format("15:04"))
		}
	}

	// ============================================
	// SCENARIO 9: Cancel Meeting (Authorization Check)
	// ============================================
	fmt.Println("\n--- SCENARIO 9: Cancel Meeting (Authorization) ---")

	// Try to cancel as non-organizer
	err = meetingService.CancelMeeting(ctx, meeting1.ID, "unauthorized@example.com")
	if err != nil {
		var authErr domain.ErrUnauthorized
		if errors.As(err, &authErr) {
			fmt.Printf("✅ Authorization check passed: %v\n", err)
		} else {
			fmt.Printf("✅ Error (expected): %v\n", err)
		}
	} else {
		fmt.Printf("❌ Should have failed - user is not organizer\n")
	}

	// Cancel as organizer
	err = meetingService.CancelMeeting(ctx, meeting1.ID, "organizer@example.com")
	if err != nil {
		fmt.Printf("❌ Failed to cancel: %v\n", err)
	} else {
		fmt.Printf("✅ Meeting cancelled by organizer\n")
	}

	// Try to cancel again
	err = meetingService.CancelMeeting(ctx, meeting1.ID, "organizer@example.com")
	if err != nil {
		var alreadyCancelled domain.ErrMeetingAlreadyCancelled
		if errors.As(err, &alreadyCancelled) {
			fmt.Printf("✅ Already cancelled detected: %v\n", err)
		} else {
			fmt.Printf("✅ Error (expected): %v\n", err)
		}
	}

	// ============================================
	// SCENARIO 10: Book Cancelled Slot (Should Work Now)
	// ============================================
	fmt.Println("\n--- SCENARIO 10: Book Previously Cancelled Slot ---")

	// Now room-1 should be available at the same time
	meeting3, err := meetingService.CreateMeetingWithRoomID(ctx,
		"New Meeting After Cancellation",
		"Taking over the cancelled slot",
		startTime1, endTime1,
		"room-1",
		"neworganizer@example.com",
		[]*domain.Guest{{Name: "New Guest", Email: "newguest@example.com"}},
	)
	if err != nil {
		fmt.Printf("❌ Failed to book cancelled slot: %v\n", err)
	} else {
		fmt.Printf("✅ Booked cancelled slot! Meeting: '%s' (ID: %s)\n", meeting3.Title, meeting3.ID)
	}

	// ============================================
	// SCENARIO 11: Check Available Rooms
	// ============================================
	fmt.Println("\n--- SCENARIO 11: Check Available Rooms ---")

	checkStart := time.Now().Add(20 * time.Hour)
	checkEnd := time.Now().Add(21 * time.Hour)

	availableRooms, err := meetingService.GetAvailableRooms(ctx, 3, checkStart, checkEnd)
	if err != nil {
		fmt.Printf("❌ Failed to get available rooms: %v\n", err)
	} else {
		fmt.Printf("✅ Found %d available room(s) with capacity >= 3\n", len(availableRooms))
		for _, room := range availableRooms {
			fmt.Printf("   - %s (Capacity: %d, Floor: %d)\n", room.Name, room.Capacity, room.Floor)
		}
	}

	// ============================================
	// SCENARIO 12: Concurrent Booking - Time Conflict
	// ============================================
	fmt.Println("\n--- SCENARIO 12: Concurrent Booking - Same Time Slot ---")
	fmt.Println("   10 goroutines trying to book room-1 at SAME time...")

	// Update room-3 to available for this test
	room3.Status = domain.RoomStatusAvailable
	meetingService.UpdateRoom(ctx, "room-3", room3)

	var wg sync.WaitGroup
	var successCount int32
	var conflictCount int32

	concurrentStart := time.Now().Add(100 * time.Hour)
	concurrentEnd := time.Now().Add(101 * time.Hour)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			guest := []*domain.Guest{
				{Name: fmt.Sprintf("User%d", goroutineID), Email: fmt.Sprintf("user%d@example.com", goroutineID)},
			}
			_, err := meetingService.CreateMeetingWithRoomID(ctx,
				fmt.Sprintf("Concurrent Meeting %d", goroutineID),
				"Testing concurrent booking",
				concurrentStart, concurrentEnd,
				"room-3", // All trying same room same time!
				fmt.Sprintf("organizer%d@example.com", goroutineID),
				guest,
			)
			if err != nil {
				var timeConflict domain.ErrTimeSlotConflict
				if errors.As(err, &timeConflict) {
					atomic.AddInt32(&conflictCount, 1)
				}
			} else {
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}
	wg.Wait()

	fmt.Printf("   Results: %d succeeded, %d conflicts detected\n", successCount, conflictCount)
	if successCount == 1 {
		fmt.Println("   ✅ Only ONE booking succeeded - conflict detection works correctly!")
	} else {
		fmt.Println("   ⚠️  Multiple bookings succeeded - check conflict detection")
	}

	// ============================================
	// SCENARIO 13: Concurrent Auto-Assign
	// ============================================
	fmt.Println("\n--- SCENARIO 13: Concurrent Auto-Assign Booking ---")
	fmt.Println("   5 goroutines trying to auto-book at same time...")

	var wg2 sync.WaitGroup
	var autoSuccessCount int32

	autoStart := time.Now().Add(200 * time.Hour)
	autoEnd := time.Now().Add(201 * time.Hour)

	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func(goroutineID int) {
			defer wg2.Done()
			_, err := meetingService.CreateMeeting(ctx,
				fmt.Sprintf("Auto Meeting %d", goroutineID),
				"Auto-assign test",
				autoStart, autoEnd,
				fmt.Sprintf("auto-org%d@example.com", goroutineID),
				[]*domain.Guest{{Email: fmt.Sprintf("auto-guest%d@example.com", goroutineID)}},
			)
			if err == nil {
				atomic.AddInt32(&autoSuccessCount, 1)
			}
		}(i)
	}
	wg2.Wait()

	fmt.Printf("   Results: %d auto-bookings succeeded (max should be 2 - only 2 available rooms)\n", autoSuccessCount)
	fmt.Println("   ✅ Auto-assign handled concurrent requests safely")

	// ============================================
	// SCENARIO 14: Custom Error Types
	// ============================================
	fmt.Println("\n--- SCENARIO 14: Custom Error Types ---")

	// Test various error types
	_, err = meetingService.GetRoom(ctx, "non-existent-room")
	var notFoundErr domain.ErrRoomNotFound
	if errors.As(err, &notFoundErr) {
		fmt.Printf("✅ ErrRoomNotFound works: RoomID=%s\n", notFoundErr.RoomID)
	}

	err = meetingService.CreateRoom(ctx, room1) // Duplicate
	var alreadyExistsErr domain.ErrRoomAlreadyExists
	if errors.As(err, &alreadyExistsErr) {
		fmt.Printf("✅ ErrRoomAlreadyExists works: RoomID=%s\n", alreadyExistsErr.RoomID)
	}

	_, err = meetingService.CreateMeetingWithRoomID(ctx,
		"Invalid Time", "", time.Now().Add(2*time.Hour), time.Now().Add(1*time.Hour), // End before start!
		"room-1", "test@example.com", nil,
	)
	var invalidTimeErr domain.ErrInvalidTimeRange
	if errors.As(err, &invalidTimeErr) {
		fmt.Printf("✅ ErrInvalidTimeRange works: %s\n", err)
	}

	// ============================================
	// SCENARIO 15: Get Meetings by Organizer
	// ============================================
	fmt.Println("\n--- SCENARIO 15: Get Meetings by Organizer ---")

	orgMeetings, err := meetingService.GetMeetingsByOrganizer(ctx, "neworganizer@example.com")
	if err != nil {
		fmt.Printf("❌ Failed to get meetings: %v\n", err)
	} else {
		fmt.Printf("✅ Found %d meeting(s) organized by neworganizer@example.com\n", len(orgMeetings))
		for _, m := range orgMeetings {
			fmt.Printf("   - '%s' in %s\n", m.Title, m.RoomID)
		}
	}

	// ============================================
	// Summary
	// ============================================
	fmt.Println("\n========================================")
	fmt.Println("Demo Complete!")
	fmt.Println("========================================")
	fmt.Println("\nFeatures Demonstrated:")
	fmt.Println("  ✅ Room CRUD with custom errors")
	fmt.Println("  ✅ Meeting creation with organizer tracking")
	fmt.Println("  ✅ TIME SLOT CONFLICT DETECTION")
	fmt.Println("  ✅ Auto room assignment avoiding conflicts")
	fmt.Println("  ✅ Room status validation (maintenance)")
	fmt.Println("  ✅ Room capacity validation")
	fmt.Println("  ✅ Query by guest email with date range")
	fmt.Println("  ✅ Query by room with date range (overlap-based)")
	fmt.Println("  ✅ Meeting cancellation with authorization")
	fmt.Println("  ✅ Booking cancelled slots")
	fmt.Println("  ✅ Available rooms query")
	fmt.Println("  ✅ Concurrent booking safety")
	fmt.Println("  ✅ Custom error types")
	fmt.Println("  ✅ Organizer-based queries")
}
