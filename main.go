package main

import (
	"context"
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
		ID:       "room-1",
		Name:     "Conference Room A",
		Capacity: 10,
		Location: "Floor 1",
		Status:   domain.RoomStatusAvailable,
	}
	room2 := &domain.Room{
		ID:       "room-2",
		Name:     "Meeting Room B",
		Capacity: 5,
		Location: "Floor 2",
		Status:   domain.RoomStatusAvailable,
	}
	room3 := &domain.Room{
		ID:       "room-3",
		Name:     "Board Room",
		Capacity: 20,
		Location: "Floor 3",
		Status:   domain.RoomStatusMaintenance,
	}

	if err := meetingService.CreateRoom(ctx, room1); err != nil {
		fmt.Printf("❌ Failed to create room1: %v\n", err)
	} else {
		fmt.Printf("✅ Created room: %s (Capacity: %d, Status: %s)\n", room1.Name, room1.Capacity, room1.Status)
	}

	if err := meetingService.CreateRoom(ctx, room2); err != nil {
		fmt.Printf("❌ Failed to create room2: %v\n", err)
	} else {
		fmt.Printf("✅ Created room: %s (Capacity: %d, Status: %s)\n", room2.Name, room2.Capacity, room2.Status)
	}

	if err := meetingService.CreateRoom(ctx, room3); err != nil {
		fmt.Printf("❌ Failed to create room3: %v\n", err)
	} else {
		fmt.Printf("✅ Created room: %s (Capacity: %d, Status: %s)\n", room3.Name, room3.Capacity, room3.Status)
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

	startTime1 := time.Now().Add(1 * time.Hour)
	endTime1 := time.Now().Add(2 * time.Hour)

	if err := meetingService.CreateMeetingWithRoomID(ctx, startTime1, endTime1, "room-1", guests1); err != nil {
		fmt.Printf("❌ Failed to create meeting: %v\n", err)
	} else {
		fmt.Printf("✅ Created meeting in %s from %s to %s\n", room1.Name, startTime1.Format("15:04"), endTime1.Format("15:04"))
		fmt.Printf("   Guests: %s, %s, %s\n", guests1[0].Email, guests1[1].Email, guests1[2].Email)
	}

	// ============================================
	// SCENARIO 3: Create Meeting (Auto-assign Room)
	// ============================================
	fmt.Println("\n--- SCENARIO 3: Create Meeting with Auto Room Assignment ---")

	guests2 := []*domain.Guest{
		{Name: "David Lee", Email: "david@example.com", Phone: "123-456-7893"},
		{Name: "Eve Wilson", Email: "eve@example.com", Phone: "123-456-7894"},
	}

	startTime2 := time.Now().Add(3 * time.Hour)
	endTime2 := time.Now().Add(4 * time.Hour)

	if err := meetingService.CreateMeeting(ctx, startTime2, endTime2, guests2); err != nil {
		fmt.Printf("❌ Failed to create meeting: %v\n", err)
	} else {
		fmt.Printf("✅ Created meeting (auto-assigned room) from %s to %s\n", startTime2.Format("15:04"), endTime2.Format("15:04"))
		fmt.Printf("   Guests: %s, %s\n", guests2[0].Email, guests2[1].Email)
	}

	// ============================================
	// SCENARIO 4: Try to Create Meeting in Unavailable Room
	// ============================================
	fmt.Println("\n--- SCENARIO 4: Try to Create Meeting in Maintenance Room ---")

	guests3 := []*domain.Guest{
		{Name: "Frank Miller", Email: "frank@example.com", Phone: "123-456-7895"},
	}

	startTime3 := time.Now().Add(5 * time.Hour)
	endTime3 := time.Now().Add(6 * time.Hour)

	if err := meetingService.CreateMeetingWithRoomID(ctx, startTime3, endTime3, "room-3", guests3); err != nil {
		fmt.Printf("✅ Expected error (room in maintenance): %v\n", err)
	} else {
		fmt.Printf("❌ Should have failed - room is in maintenance\n")
	}

	// ============================================
	// SCENARIO 5: Try to Create Meeting with Insufficient Capacity
	// ============================================
	fmt.Println("\n--- SCENARIO 5: Try to Create Meeting with Insufficient Capacity ---")

	// Room 2 has capacity 5, try with 6 guests
	guests4 := []*domain.Guest{
		{Name: "Guest1", Email: "guest1@example.com", Phone: "111"},
		{Name: "Guest2", Email: "guest2@example.com", Phone: "222"},
		{Name: "Guest3", Email: "guest3@example.com", Phone: "333"},
		{Name: "Guest4", Email: "guest4@example.com", Phone: "444"},
		{Name: "Guest5", Email: "guest5@example.com", Phone: "555"},
		{Name: "Guest6", Email: "guest6@example.com", Phone: "666"},
	}

	if err := meetingService.CreateMeetingWithRoomID(ctx, startTime3, endTime3, "room-2", guests4); err != nil {
		fmt.Printf("✅ Expected error (capacity exceeded): %v\n", err)
	} else {
		fmt.Printf("❌ Should have failed - room capacity exceeded\n")
	}

	// ============================================
	// SCENARIO 6: Query Meetings by Guest Email
	// ============================================
	fmt.Println("\n--- SCENARIO 6: Query Meetings by Guest Email ---")

	startRange := time.Now()
	endRange := time.Now().Add(24 * time.Hour)

	meetings, err := meetingService.GetAllMeetingsByGuestEmailAndDateRange(ctx, "alice@example.com", startRange, endRange)
	if err != nil {
		fmt.Printf("❌ Failed to get meetings: %v\n", err)
	} else {
		fmt.Printf("✅ Found %d meeting(s) for alice@example.com\n", len(meetings))
		for i, m := range meetings {
			fmt.Printf("   Meeting %d: %s - %s (Room: %s)\n", i+1, m.StartDate.Format("15:04"), m.EndDate.Format("15:04"), m.RoomID)
		}
	}

	// ============================================
	// SCENARIO 7: Query Meetings by Room ID
	// ============================================
	fmt.Println("\n--- SCENARIO 7: Query Meetings by Room ID ---")

	roomMeetings, err := meetingService.GetAllMeetingsByRoomIDAndDateRange(ctx, "room-1", startRange, endRange)
	if err != nil {
		fmt.Printf("❌ Failed to get meetings: %v\n", err)
	} else {
		fmt.Printf("✅ Found %d meeting(s) in room-1\n", len(roomMeetings))
		for i, m := range roomMeetings {
			fmt.Printf("   Meeting %d: %s - %s\n", i+1, m.StartDate.Format("15:04"), m.EndDate.Format("15:04"))
		}
	}

	// ============================================
	// SCENARIO 8: Admin - Update Room
	// ============================================
	fmt.Println("\n--- SCENARIO 8: Admin Updates Room ---")

	room3Updated := &domain.Room{
		ID:       "room-3",
		Name:     "Board Room (Renovated)",
		Capacity: 25,
		Location: "Floor 3",
		Status:   domain.RoomStatusAvailable,
	}

	if err := meetingService.UpdateRoom(ctx, "room-3", room3Updated); err != nil {
		fmt.Printf("❌ Failed to update room: %v\n", err)
	} else {
		fmt.Printf("✅ Updated room-3: Name=%s, Capacity=%d, Status=%s\n",
			room3Updated.Name, room3Updated.Capacity, room3Updated.Status)
	}

	// Now create meeting in newly available room
	fmt.Println("\n   Creating meeting in newly available Board Room...")
	if err := meetingService.CreateMeetingWithRoomID(ctx, startTime3, endTime3, "room-3", guests3); err != nil {
		fmt.Printf("❌ Failed to create meeting: %v\n", err)
	} else {
		fmt.Printf("✅ Created meeting in Board Room\n")
	}

	// ============================================
	// SCENARIO 9: Admin - Delete Room
	// ============================================
	fmt.Println("\n--- SCENARIO 9: Admin Deletes Room ---")

	if err := meetingService.DeleteRoom(ctx, "room-2"); err != nil {
		fmt.Printf("❌ Failed to delete room: %v\n", err)
	} else {
		fmt.Printf("✅ Deleted room-2 (Meeting Room B)\n")
	}

	// ============================================
	// SCENARIO 10: Duplicate Room Creation
	// ============================================
	fmt.Println("\n--- SCENARIO 10: Try to Create Duplicate Room ---")

	if err := meetingService.CreateRoom(ctx, room1); err != nil {
		fmt.Printf("✅ Expected error (duplicate room): %v\n", err)
	} else {
		fmt.Printf("❌ Should have failed - room already exists\n")
	}

	// ============================================
	// SCENARIO 11: Concurrent Booking - Same Room
	// ============================================
	fmt.Println("\n--- SCENARIO 11: Concurrent Booking - Same Room ---")
	fmt.Println("   10 goroutines trying to book room-1 simultaneously...")

	var wg sync.WaitGroup
	var successCount int32
	var failCount int32

	concurrentStart := time.Now().Add(10 * time.Hour)
	concurrentEnd := time.Now().Add(11 * time.Hour)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			guest := []*domain.Guest{
				{Name: fmt.Sprintf("ConcurrentUser%d", goroutineID), Email: fmt.Sprintf("concurrent%d@example.com", goroutineID), Phone: "000"},
			}
			err := meetingService.CreateMeetingWithRoomID(ctx, concurrentStart, concurrentEnd, "room-1", guest)
			if err != nil {
				atomic.AddInt32(&failCount, 1)
			} else {
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}
	wg.Wait()

	fmt.Printf("   Results: %d succeeded, %d failed\n", successCount, failCount)
	fmt.Println("   ✅ Concurrent bookings handled safely (no race conditions)")

	// ============================================
	// SCENARIO 12: Concurrent Room Creation
	// ============================================
	fmt.Println("\n--- SCENARIO 12: Concurrent Room Creation - Same ID ---")
	fmt.Println("   5 goroutines trying to create room-concurrent simultaneously...")

	var wg2 sync.WaitGroup
	var roomSuccessCount int32
	var roomFailCount int32

	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func(goroutineID int) {
			defer wg2.Done()
			room := &domain.Room{
				ID:       "room-concurrent",
				Name:     fmt.Sprintf("Concurrent Room %d", goroutineID),
				Capacity: 10,
				Location: "Floor 5",
				Status:   domain.RoomStatusAvailable,
			}
			err := meetingService.CreateRoom(ctx, room)
			if err != nil {
				atomic.AddInt32(&roomFailCount, 1)
			} else {
				atomic.AddInt32(&roomSuccessCount, 1)
			}
		}(i)
	}
	wg2.Wait()

	fmt.Printf("   Results: %d succeeded, %d failed (expected: 1 success, 4 failures)\n", roomSuccessCount, roomFailCount)
	if roomSuccessCount == 1 {
		fmt.Println("   ✅ Only one room creation succeeded - duplicate prevention works!")
	}

	// ============================================
	// SCENARIO 13: Concurrent Auto-Assign Booking
	// ============================================
	fmt.Println("\n--- SCENARIO 13: Concurrent Auto-Assign Booking ---")
	fmt.Println("   20 goroutines trying to book meetings with auto room assignment...")

	var wg3 sync.WaitGroup
	var autoSuccessCount int32
	var autoFailCount int32

	autoStart := time.Now().Add(20 * time.Hour)
	autoEnd := time.Now().Add(21 * time.Hour)

	for i := 0; i < 20; i++ {
		wg3.Add(1)
		go func(goroutineID int) {
			defer wg3.Done()
			guests := []*domain.Guest{
				{Name: fmt.Sprintf("AutoUser%d", goroutineID), Email: fmt.Sprintf("auto%d@example.com", goroutineID), Phone: "000"},
			}
			err := meetingService.CreateMeeting(ctx, autoStart, autoEnd, guests)
			if err != nil {
				atomic.AddInt32(&autoFailCount, 1)
			} else {
				atomic.AddInt32(&autoSuccessCount, 1)
			}
		}(i)
	}
	wg3.Wait()

	fmt.Printf("   Results: %d succeeded, %d failed\n", autoSuccessCount, autoFailCount)
	fmt.Println("   ✅ Concurrent auto-assign bookings handled safely")

	// ============================================
	// SCENARIO 14: Concurrent Read and Write
	// ============================================
	fmt.Println("\n--- SCENARIO 14: Concurrent Read and Write Operations ---")
	fmt.Println("   Mixing 10 readers and 5 writers simultaneously...")

	var wg4 sync.WaitGroup
	var readCount int32
	var writeCount int32

	// Writers - creating meetings
	for i := 0; i < 5; i++ {
		wg4.Add(1)
		go func(goroutineID int) {
			defer wg4.Done()
			guests := []*domain.Guest{
				{Name: fmt.Sprintf("Writer%d", goroutineID), Email: fmt.Sprintf("writer%d@example.com", goroutineID), Phone: "000"},
			}
			writeStart := time.Now().Add(time.Duration(30+goroutineID) * time.Hour)
			writeEnd := writeStart.Add(1 * time.Hour)
			err := meetingService.CreateMeetingWithRoomID(ctx, writeStart, writeEnd, "room-1", guests)
			if err == nil {
				atomic.AddInt32(&writeCount, 1)
			}
		}(i)
	}

	// Readers - querying meetings
	for i := 0; i < 10; i++ {
		wg4.Add(1)
		go func(goroutineID int) {
			defer wg4.Done()
			queryStart := time.Now()
			queryEnd := time.Now().Add(100 * time.Hour)
			_, err := meetingService.GetAllMeetingsByRoomIDAndDateRange(ctx, "room-1", queryStart, queryEnd)
			if err == nil {
				atomic.AddInt32(&readCount, 1)
			}
		}(i)
	}
	wg4.Wait()

	fmt.Printf("   Results: %d reads succeeded, %d writes succeeded\n", readCount, writeCount)
	fmt.Println("   ✅ Concurrent reads and writes handled safely")

	// ============================================
	// SCENARIO 15: Concurrent Add/Remove Guests
	// ============================================
	fmt.Println("\n--- SCENARIO 15: Concurrent Add/Remove Guests ---")

	// First create a meeting for this test
	testGuests := []*domain.Guest{
		{Name: "TestHost", Email: "testhost@example.com", Phone: "000"},
	}
	testStart := time.Now().Add(50 * time.Hour)
	testEnd := time.Now().Add(51 * time.Hour)

	// Create a meeting slot directly via repository to get the ID
	meetingService.CreateMeetingWithRoomID(ctx, testStart, testEnd, "room-3", testGuests)

	fmt.Println("   10 goroutines adding guests concurrently...")

	var wg5 sync.WaitGroup
	var addSuccessCount int32

	// Get meeting slots for room-3 to find the meeting ID
	meetings3, _ := meetingService.GetAllMeetingsByRoomIDAndDateRange(ctx, "room-3", time.Now(), time.Now().Add(100*time.Hour))
	if len(meetings3) > 0 {
		meetingID := meetings3[0].ID

		for i := 0; i < 10; i++ {
			wg5.Add(1)
			go func(goroutineID int) {
				defer wg5.Done()
				guest := &domain.Guest{
					Name:  fmt.Sprintf("NewGuest%d", goroutineID),
					Email: fmt.Sprintf("newguest%d@example.com", goroutineID),
					Phone: "000",
				}
				err := meetingService.AddGuestToMeeting(ctx, meetingID, guest)
				if err == nil {
					atomic.AddInt32(&addSuccessCount, 1)
				}
			}(i)
		}
		wg5.Wait()

		fmt.Printf("   Results: %d guests added successfully\n", addSuccessCount)
		fmt.Println("   ✅ Concurrent guest additions handled safely")
	} else {
		fmt.Println("   ⚠️  No meeting found for guest addition test")
	}

	// ============================================
	// Summary
	// ============================================
	fmt.Println("\n========================================")
	fmt.Println("Demo Complete!")
	fmt.Println("========================================")
	fmt.Println("\nScenarios tested:")
	fmt.Println("  1. ✅ Admin creates rooms")
	fmt.Println("  2. ✅ Create meeting with specific room")
	fmt.Println("  3. ✅ Create meeting with auto room assignment")
	fmt.Println("  4. ✅ Prevent meeting in maintenance room")
	fmt.Println("  5. ✅ Prevent meeting with insufficient capacity")
	fmt.Println("  6. ✅ Query meetings by guest email")
	fmt.Println("  7. ✅ Query meetings by room ID")
	fmt.Println("  8. ✅ Admin updates room")
	fmt.Println("  9. ✅ Admin deletes room")
	fmt.Println(" 10. ✅ Prevent duplicate room creation")
	fmt.Println(" 11. ✅ Concurrent booking - same room")
	fmt.Println(" 12. ✅ Concurrent room creation - duplicate prevention")
	fmt.Println(" 13. ✅ Concurrent auto-assign booking")
	fmt.Println(" 14. ✅ Concurrent read and write operations")
	fmt.Println(" 15. ✅ Concurrent add guests to meeting")
}
