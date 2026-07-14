package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tradieconnect/backend/internal/config"
	"tradieconnect/backend/internal/platform/database"
)

type demoConfig struct {
	AdminEmail       string
	AdminPassword    string
	CustomerEmail    string
	CustomerPassword string
	TradieEmail      string
	TradiePassword   string
}

type seedResult struct {
	AdminEmail         string
	AdminPassword      string
	CustomerEmail      string
	CustomerPassword   string
	TradieEmail        string
	TradiePassword     string
	TradieProfileID    string
	PendingTradieEmail string
	PendingTradieID    string
	CompletedJobID     string
	OpenJobID          string
	AcceptedQuoteJobID string
	TotalTradies       int
	TotalJobs          int
	TotalQuotes        int
	TotalReviews       int
}

type tradieProfileInput struct {
	UserID             int64
	BusinessName       string
	Description        string
	Phone              string
	Website            string
	VerificationStatus string
	IsFeatured         bool
}

type customerSeed struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
	Phone     string
	Suburb    string
	Postcode  string
}

type tradieSeed struct {
	Email              string
	Password           string
	BusinessName       string
	Description        string
	Phone              string
	Website            string
	VerificationStatus string
	IsFeatured         bool
	CategorySlugs      []string
	ServiceAreas       []serviceArea
}

type quoteSeed struct {
	Amount      float64
	Message     string
	Timeline    string
	Status      string
	MatchStatus string
}

type matchSeed struct {
	TradieEmail string
	Score       int
	Reason      string
	Quote       *quoteSeed
}

type reviewSeed struct {
	CustomerEmail string
	TradieEmail   string
	Rating        int
	Title         string
	Comment       string
	Status        string
}

type jobSeed struct {
	CustomerEmail string
	CategorySlug  string
	Title         string
	Description   string
	Urgency       string
	PreferredTime string
	Suburb        string
	Postcode      string
	BudgetMin     float64
	BudgetMax     float64
	PropertyType  string
	Status        string
	Matches       []matchSeed
	Reviews       []reviewSeed
}

func main() {
	appCfg := config.Load()
	db, err := database.OpenPostgres(appCfg.Database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open postgres: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	cfg := loadDemoConfig()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	var result seedResult
	if err := database.InTx(ctx, db, func(tx *sql.Tx) error {
		seeded, seedErr := seedDemoData(ctx, tx, cfg)
		if seedErr != nil {
			return seedErr
		}
		result = seeded
		return nil
	}); err != nil {
		fmt.Fprintf(os.Stderr, "seed demo data: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("demo seed completed successfully")
	fmt.Println("")
	fmt.Println("Demo credentials")
	fmt.Printf("Admin    : %s / %s\n", result.AdminEmail, result.AdminPassword)
	fmt.Printf("Customer : %s / %s\n", result.CustomerEmail, result.CustomerPassword)
	fmt.Printf("Tradie   : %s / %s\n", result.TradieEmail, result.TradiePassword)
	fmt.Println("")
	fmt.Println("Seeded entities")
	fmt.Printf("Verified tradie profile : %s\n", result.TradieProfileID)
	fmt.Printf("Pending tradie profile  : %s (%s)\n", result.PendingTradieID, result.PendingTradieEmail)
	fmt.Printf("Completed job           : %s\n", result.CompletedJobID)
	fmt.Printf("Open job                : %s\n", result.OpenJobID)
	fmt.Println("")
	fmt.Println("Dataset summary")
	fmt.Printf("Tradie profiles : %d\n", result.TotalTradies)
	fmt.Printf("Jobs            : %d\n", result.TotalJobs)
	fmt.Printf("Quotes          : %d\n", result.TotalQuotes)
	fmt.Printf("Reviews         : %d\n", result.TotalReviews)
}

func loadDemoConfig() demoConfig {
	return demoConfig{
		AdminEmail:       envOrDefault("DEMO_ADMIN_EMAIL", "admin@tradieconnect.local"),
		AdminPassword:    envOrDefault("DEMO_ADMIN_PASSWORD", "Admin@12345"),
		CustomerEmail:    envOrDefault("DEMO_CUSTOMER_EMAIL", "customer@tradieconnect.local"),
		CustomerPassword: envOrDefault("DEMO_CUSTOMER_PASSWORD", "Customer@12345"),
		TradieEmail:      envOrDefault("DEMO_TRADIE_EMAIL", "tradie@tradieconnect.local"),
		TradiePassword:   envOrDefault("DEMO_TRADIE_PASSWORD", "Tradie@12345"),
	}
}

func seedDemoData(ctx context.Context, tx *sql.Tx, cfg demoConfig) (seedResult, error) {
	roleIDs, err := getRoleIDs(ctx, tx)
	if err != nil {
		return seedResult{}, err
	}

	adminUserID, err := ensureUserWithRole(ctx, tx, cfg.AdminEmail, cfg.AdminPassword, roleIDs["admin"])
	if err != nil {
		return seedResult{}, fmt.Errorf("ensure admin user: %w", err)
	}

	if err := ensureFeatureFlagDefaults(ctx, tx); err != nil {
		return seedResult{}, fmt.Errorf("ensure feature flag defaults: %w", err)
	}

	categoryIDs, err := getCategoryIDsBySlug(ctx, tx, []string{
		"plumbing",
		"electrical",
		"carpentry",
		"painting",
		"cleaning",
		"gardening",
		"roof-repair",
		"pest-control",
		"appliance-repair",
		"handyman",
	})
	if err != nil {
		return seedResult{}, fmt.Errorf("load category map: %w", err)
	}

	customers := []customerSeed{
		{
			Email:     cfg.CustomerEmail,
			Password:  cfg.CustomerPassword,
			FirstName: "Chris",
			LastName:  "Customer",
			Phone:     "0400000111",
			Suburb:    "Parramatta",
			Postcode:  "2150",
		},
		{
			Email:     "customer.two@tradieconnect.local",
			Password:  "Customer2@12345",
			FirstName: "Taylor",
			LastName:  "Homeowner",
			Phone:     "0400000222",
			Suburb:    "Sydney",
			Postcode:  "2000",
		},
		{
			Email:     "customer.three@tradieconnect.local",
			Password:  "Customer3@12345",
			FirstName: "Jordan",
			LastName:  "Renter",
			Phone:     "0400000333",
			Suburb:    "Chatswood",
			Postcode:  "2067",
		},
	}

	customerProfiles := make(map[string]string, len(customers))
	for _, customer := range customers {
		userID, userErr := ensureUserWithRole(ctx, tx, customer.Email, customer.Password, roleIDs["customer"])
		if userErr != nil {
			return seedResult{}, fmt.Errorf("ensure customer user %s: %w", customer.Email, userErr)
		}

		profileID, profileErr := ensureCustomerProfile(
			ctx,
			tx,
			userID,
			customer.FirstName,
			customer.LastName,
			customer.Phone,
			customer.Suburb,
			customer.Postcode,
		)
		if profileErr != nil {
			return seedResult{}, fmt.Errorf("ensure customer profile %s: %w", customer.Email, profileErr)
		}

		customerProfiles[customer.Email] = profileID
	}

	pendingTradieEmail := "pending.tradie@tradieconnect.local"
	tradies := []tradieSeed{
		{
			Email:              cfg.TradieEmail,
			Password:           cfg.TradiePassword,
			BusinessName:       "Spark & Pipe Services",
			Description:        "Licensed plumbing and electrical maintenance team.",
			Phone:              "0400123456",
			Website:            "https://spark-pipe.demo",
			VerificationStatus: "verified",
			IsFeatured:         true,
			CategorySlugs:      []string{"plumbing", "electrical"},
			ServiceAreas: []serviceArea{
				{City: "Parramatta", Postcode: "2150"},
				{City: "Sydney", Postcode: "2000"},
			},
		},
		{
			Email:              pendingTradieEmail,
			Password:           "TradiePending@12345",
			BusinessName:       "Pending Tradie Services",
			Description:        "Example pending verification tradie for admin moderation.",
			Phone:              "0400222333",
			Website:            "https://pending-tradie.demo",
			VerificationStatus: "pending",
			IsFeatured:         false,
			CategorySlugs:      []string{"cleaning"},
			ServiceAreas: []serviceArea{
				{City: "Parramatta", Postcode: "2150"},
			},
		},
		{
			Email:              "harbour.plumbing@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "Harbour Plumbing Co",
			Description:        "Residential and strata plumbing with rapid callouts.",
			Phone:              "0400555001",
			Website:            "https://harbour-plumbing.demo",
			VerificationStatus: "verified",
			IsFeatured:         true,
			CategorySlugs:      []string{"plumbing"},
			ServiceAreas: []serviceArea{
				{City: "Sydney", Postcode: "2000"},
				{City: "North Sydney", Postcode: "2060"},
			},
		},
		{
			Email:              "swift.electrical@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "Swift Electrical Group",
			Description:        "Switchboard, safety, and emergency electrical services.",
			Phone:              "0400555002",
			Website:            "https://swift-electrical.demo",
			VerificationStatus: "verified",
			IsFeatured:         false,
			CategorySlugs:      []string{"electrical"},
			ServiceAreas: []serviceArea{
				{City: "Chatswood", Postcode: "2067"},
				{City: "Parramatta", Postcode: "2150"},
			},
		},
		{
			Email:              "cleanflow@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "CleanFlow Property Services",
			Description:        "End-of-lease and deep-clean teams for homes and offices.",
			Phone:              "0400555003",
			Website:            "https://cleanflow.demo",
			VerificationStatus: "verified",
			IsFeatured:         false,
			CategorySlugs:      []string{"cleaning"},
			ServiceAreas: []serviceArea{
				{City: "Parramatta", Postcode: "2150"},
				{City: "Sydney", Postcode: "2000"},
			},
		},
		{
			Email:              "greenhands@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "GreenHands Gardening",
			Description:        "Reliable lawn, hedge, and seasonal garden maintenance.",
			Phone:              "0400555004",
			Website:            "https://greenhands.demo",
			VerificationStatus: "verified",
			IsFeatured:         false,
			CategorySlugs:      []string{"gardening"},
			ServiceAreas: []serviceArea{
				{City: "Parramatta", Postcode: "2150"},
				{City: "Penrith", Postcode: "2750"},
			},
		},
		{
			Email:              "apex.handyman@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "Apex Handyman & Carpentry",
			Description:        "General repairs, doors, decks, and small carpentry jobs.",
			Phone:              "0400555005",
			Website:            "https://apex-handyman.demo",
			VerificationStatus: "verified",
			IsFeatured:         true,
			CategorySlugs:      []string{"handyman", "carpentry"},
			ServiceAreas: []serviceArea{
				{City: "Blacktown", Postcode: "2148"},
				{City: "Parramatta", Postcode: "2150"},
			},
		},
		{
			Email:              "pestshield@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "PestShield Control",
			Description:        "Fast inspections and treatment plans for common pests.",
			Phone:              "0400555006",
			Website:            "https://pestshield.demo",
			VerificationStatus: "verified",
			IsFeatured:         false,
			CategorySlugs:      []string{"pest-control"},
			ServiceAreas: []serviceArea{
				{City: "Liverpool", Postcode: "2170"},
				{City: "Parramatta", Postcode: "2150"},
			},
		},
		{
			Email:              "rooftop.care@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "Rooftop Care Services",
			Description:        "Roof repair and leak inspection specialists.",
			Phone:              "0400555007",
			Website:            "https://rooftop-care.demo",
			VerificationStatus: "rejected",
			IsFeatured:         false,
			CategorySlugs:      []string{"roof-repair"},
			ServiceAreas: []serviceArea{
				{City: "Wollongong", Postcode: "2500"},
			},
		},
		{
			Email:              "appliance.rescue@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "Appliance Rescue",
			Description:        "In-home diagnosis and repairs for common whitegoods.",
			Phone:              "0400555008",
			Website:            "https://appliance-rescue.demo",
			VerificationStatus: "verified",
			IsFeatured:         true,
			CategorySlugs:      []string{"appliance-repair"},
			ServiceAreas: []serviceArea{
				{City: "Ryde", Postcode: "2112"},
				{City: "Chatswood", Postcode: "2067"},
			},
		},
		{
			Email:              "paint.pro@tradieconnect.local",
			Password:           "Tradie@12345",
			BusinessName:       "PaintPro Finishes",
			Description:        "Interior and exterior painting for homes and small offices.",
			Phone:              "0400555009",
			Website:            "https://paintpro.demo",
			VerificationStatus: "verified",
			IsFeatured:         false,
			CategorySlugs:      []string{"painting"},
			ServiceAreas: []serviceArea{
				{City: "North Sydney", Postcode: "2060"},
				{City: "Sydney", Postcode: "2000"},
			},
		},
	}

	tradieProfiles := make(map[string]string, len(tradies))
	for _, tradie := range tradies {
		userID, userErr := ensureUserWithRole(ctx, tx, tradie.Email, tradie.Password, roleIDs["tradie"])
		if userErr != nil {
			return seedResult{}, fmt.Errorf("ensure tradie user %s: %w", tradie.Email, userErr)
		}

		profileID, profileErr := ensureTradieProfile(ctx, tx, tradieProfileInput{
			UserID:             userID,
			BusinessName:       tradie.BusinessName,
			Description:        tradie.Description,
			Phone:              tradie.Phone,
			Website:            tradie.Website,
			VerificationStatus: tradie.VerificationStatus,
			IsFeatured:         tradie.IsFeatured,
		})
		if profileErr != nil {
			return seedResult{}, fmt.Errorf("ensure tradie profile %s: %w", tradie.Email, profileErr)
		}

		categoryIDsForTradie, categoryErr := categoryIDsForSlugs(tradie.CategorySlugs, categoryIDs)
		if categoryErr != nil {
			return seedResult{}, fmt.Errorf("resolve tradie categories %s: %w", tradie.Email, categoryErr)
		}
		if err := replaceTradieCategories(ctx, tx, profileID, categoryIDsForTradie); err != nil {
			return seedResult{}, fmt.Errorf("replace tradie categories %s: %w", tradie.Email, err)
		}
		if err := replaceServiceAreas(ctx, tx, profileID, tradie.ServiceAreas); err != nil {
			return seedResult{}, fmt.Errorf("replace service areas %s: %w", tradie.Email, err)
		}

		tradieProfiles[tradie.Email] = profileID
	}

	jobs := []jobSeed{
		{
			CustomerEmail: cfg.CustomerEmail,
			CategorySlug:  "plumbing",
			Title:         "Demo Completed Job - Leaking kitchen tap",
			Description:   "Kitchen tap is leaking and needs replacement washers.",
			Urgency:       "within_week",
			PreferredTime: "Weekday mornings",
			Suburb:        "Parramatta",
			Postcode:      "2150",
			BudgetMin:     120,
			BudgetMax:     350,
			PropertyType:  "house",
			Status:        "completed",
			Matches: []matchSeed{
				{
					TradieEmail: cfg.TradieEmail,
					Score:       95,
					Reason:      "Category + postcode + suburb + rating",
					Quote: &quoteSeed{
						Amount:      320,
						Message:     "Can complete this week with parts included.",
						Timeline:    "2 days",
						Status:      "accepted",
						MatchStatus: "quoted",
					},
				},
			},
			Reviews: []reviewSeed{
				{
					CustomerEmail: cfg.CustomerEmail,
					TradieEmail:   cfg.TradieEmail,
					Rating:        5,
					Title:         "Excellent tradie",
					Comment:       "Arrived on time and fixed everything cleanly.",
					Status:        "published",
				},
			},
		},
		{
			CustomerEmail: cfg.CustomerEmail,
			CategorySlug:  "electrical",
			Title:         "Demo Open Job - Faulty power point",
			Description:   "Power point in study room intermittently trips.",
			Urgency:       "urgent",
			PreferredTime: "Any afternoon",
			Suburb:        "Parramatta",
			Postcode:      "2150",
			BudgetMin:     150,
			BudgetMax:     500,
			PropertyType:  "house",
			Status:        "open",
			Matches: []matchSeed{
				{
					TradieEmail: cfg.TradieEmail,
					Score:       90,
					Reason:      "Category + postcode + suburb",
					Quote: &quoteSeed{
						Amount:      220,
						Message:     "Ready to inspect today if needed.",
						Timeline:    "1 day",
						Status:      "submitted",
						MatchStatus: "quoted",
					},
				},
				{
					TradieEmail: "swift.electrical@tradieconnect.local",
					Score:       88,
					Reason:      "Category + nearby postcode",
					Quote:       nil,
				},
			},
		},
		{
			CustomerEmail: cfg.CustomerEmail,
			CategorySlug:  "cleaning",
			Title:         "Demo Open Job - End of lease cleaning",
			Description:   "2 bedroom apartment needs full end-of-lease clean.",
			Urgency:       "within_week",
			PreferredTime: "Saturday morning",
			Suburb:        "Sydney",
			Postcode:      "2000",
			BudgetMin:     250,
			BudgetMax:     550,
			PropertyType:  "apartment",
			Status:        "open",
			Matches: []matchSeed{
				{
					TradieEmail: "cleanflow@tradieconnect.local",
					Score:       91,
					Reason:      "Category + exact postcode",
					Quote: &quoteSeed{
						Amount:      420,
						Message:     "Includes oven and carpet steam clean.",
						Timeline:    "Same day",
						Status:      "submitted",
						MatchStatus: "quoted",
					},
				},
			},
		},
		{
			CustomerEmail: "customer.two@tradieconnect.local",
			CategorySlug:  "gardening",
			Title:         "Demo Open Job - Garden tidy before inspection",
			Description:   "Need lawn mowing, hedge trim, and green waste removal.",
			Urgency:       "flexible",
			PreferredTime: "Next week",
			Suburb:        "Parramatta",
			Postcode:      "2150",
			BudgetMin:     180,
			BudgetMax:     420,
			PropertyType:  "house",
			Status:        "open",
			Matches: []matchSeed{
				{
					TradieEmail: "greenhands@tradieconnect.local",
					Score:       89,
					Reason:      "Category + suburb coverage",
					Quote:       nil,
				},
			},
		},
		{
			CustomerEmail: "customer.three@tradieconnect.local",
			CategorySlug:  "appliance-repair",
			Title:         "Demo Completed Job - Washing machine not draining",
			Description:   "Front loader stops mid-cycle and leaves water in the drum.",
			Urgency:       "within_week",
			PreferredTime: "Weekday after 4pm",
			Suburb:        "Chatswood",
			Postcode:      "2067",
			BudgetMin:     150,
			BudgetMax:     420,
			PropertyType:  "apartment",
			Status:        "completed",
			Matches: []matchSeed{
				{
					TradieEmail: "appliance.rescue@tradieconnect.local",
					Score:       94,
					Reason:      "Category + suburb + featured profile",
					Quote: &quoteSeed{
						Amount:      280,
						Message:     "Likely pump blockage; parts included if needed.",
						Timeline:    "1 day",
						Status:      "accepted",
						MatchStatus: "quoted",
					},
				},
			},
			Reviews: []reviewSeed{
				{
					CustomerEmail: "customer.three@tradieconnect.local",
					TradieEmail:   "appliance.rescue@tradieconnect.local",
					Rating:        5,
					Title:         "Quick and professional",
					Comment:       "Explained the fix clearly and completed same day.",
					Status:        "published",
				},
			},
		},
		{
			CustomerEmail: cfg.CustomerEmail,
			CategorySlug:  "pest-control",
			Title:         "Demo Completed Job - Ant infestation in kitchen",
			Description:   "Recurring ants near pantry and sink area.",
			Urgency:       "within_week",
			PreferredTime: "Any morning",
			Suburb:        "Parramatta",
			Postcode:      "2150",
			BudgetMin:     120,
			BudgetMax:     300,
			PropertyType:  "house",
			Status:        "completed",
			Matches: []matchSeed{
				{
					TradieEmail: "pestshield@tradieconnect.local",
					Score:       87,
					Reason:      "Category + postcode",
					Quote: &quoteSeed{
						Amount:      190,
						Message:     "Two-stage treatment included.",
						Timeline:    "2 visits over 10 days",
						Status:      "accepted",
						MatchStatus: "quoted",
					},
				},
			},
			Reviews: []reviewSeed{
				{
					CustomerEmail: cfg.CustomerEmail,
					TradieEmail:   "pestshield@tradieconnect.local",
					Rating:        4,
					Title:         "Good service",
					Comment:       "Issue improved quickly after treatment.",
					Status:        "hidden",
				},
			},
		},
		{
			CustomerEmail: "customer.two@tradieconnect.local",
			CategorySlug:  "handyman",
			Title:         "Demo Completed Job - Door hinges and shelf install",
			Description:   "Need two loose hinges fixed and one wall shelf installed.",
			Urgency:       "flexible",
			PreferredTime: "Weekend",
			Suburb:        "Blacktown",
			Postcode:      "2148",
			BudgetMin:     160,
			BudgetMax:     420,
			PropertyType:  "house",
			Status:        "completed",
			Matches: []matchSeed{
				{
					TradieEmail: "apex.handyman@tradieconnect.local",
					Score:       90,
					Reason:      "Category + nearby suburb + featured profile",
					Quote: &quoteSeed{
						Amount:      260,
						Message:     "All materials included except shelf hardware.",
						Timeline:    "Half day",
						Status:      "accepted",
						MatchStatus: "quoted",
					},
				},
			},
			Reviews: []reviewSeed{
				{
					CustomerEmail: "customer.two@tradieconnect.local",
					TradieEmail:   "apex.handyman@tradieconnect.local",
					Rating:        5,
					Title:         "Great workmanship",
					Comment:       "Clean install and very easy to communicate with.",
					Status:        "published",
				},
			},
		},
		{
			CustomerEmail: cfg.CustomerEmail,
			CategorySlug:  "painting",
			Title:         "Demo Cancelled Job - Bedroom repaint",
			Description:   "Repaint one bedroom after water stain repairs.",
			Urgency:       "flexible",
			PreferredTime: "Next month",
			Suburb:        "North Sydney",
			Postcode:      "2060",
			BudgetMin:     400,
			BudgetMax:     900,
			PropertyType:  "apartment",
			Status:        "cancelled",
			Matches:       nil,
			Reviews:       nil,
		},
		{
			CustomerEmail: "customer.three@tradieconnect.local",
			CategorySlug:  "roof-repair",
			Title:         "Demo Open Job - Roof leak during heavy rain",
			Description:   "Water drips near ceiling cornice when it rains heavily.",
			Urgency:       "urgent",
			PreferredTime: "ASAP",
			Suburb:        "Wollongong",
			Postcode:      "2500",
			BudgetMin:     350,
			BudgetMax:     1200,
			PropertyType:  "house",
			Status:        "open",
			Matches: []matchSeed{
				{
					TradieEmail: "rooftop.care@tradieconnect.local",
					Score:       86,
					Reason:      "Category + exact postcode",
					Quote:       nil,
				},
			},
		},
		{
			CustomerEmail: "customer.two@tradieconnect.local",
			CategorySlug:  "plumbing",
			Title:         "Demo Completed Job - Hot water pressure issue",
			Description:   "Low hot water pressure in two bathrooms.",
			Urgency:       "within_week",
			PreferredTime: "Weekday mornings",
			Suburb:        "Sydney",
			Postcode:      "2000",
			BudgetMin:     200,
			BudgetMax:     650,
			PropertyType:  "apartment",
			Status:        "completed",
			Matches: []matchSeed{
				{
					TradieEmail: "harbour.plumbing@tradieconnect.local",
					Score:       92,
					Reason:      "Category + exact area + featured profile",
					Quote: &quoteSeed{
						Amount:      480,
						Message:     "Will inspect pressure regulator and hot water line.",
						Timeline:    "1 day",
						Status:      "accepted",
						MatchStatus: "quoted",
					},
				},
			},
			Reviews: []reviewSeed{
				{
					CustomerEmail: "customer.two@tradieconnect.local",
					TradieEmail:   "harbour.plumbing@tradieconnect.local",
					Rating:        5,
					Title:         "Solved it quickly",
					Comment:       "Good diagnostics and fair pricing.",
					Status:        "published",
				},
			},
		},
	}

	totalJobs := 0
	totalQuotes := 0
	totalReviews := 0

	var completedJobID string
	var openJobID string

	for _, job := range jobs {
		customerID, ok := customerProfiles[job.CustomerEmail]
		if !ok {
			return seedResult{}, fmt.Errorf("job customer profile missing for %s", job.CustomerEmail)
		}

		categoryID, ok := categoryIDs[job.CategorySlug]
		if !ok {
			return seedResult{}, fmt.Errorf("job category slug not found: %s", job.CategorySlug)
		}

		jobID, jobErr := ensureJob(ctx, tx, jobInput{
			CustomerID:    customerID,
			CategoryID:    categoryID,
			Title:         job.Title,
			Description:   job.Description,
			Urgency:       job.Urgency,
			PreferredTime: job.PreferredTime,
			Suburb:        job.Suburb,
			Postcode:      job.Postcode,
			BudgetMin:     job.BudgetMin,
			BudgetMax:     job.BudgetMax,
			PropertyType:  job.PropertyType,
			Status:        job.Status,
		})
		if jobErr != nil {
			return seedResult{}, fmt.Errorf("ensure job %s: %w", job.Title, jobErr)
		}
		totalJobs++

		if completedJobID == "" && job.Status == "completed" {
			completedJobID = jobID
		}
		if openJobID == "" && job.Status == "open" {
			openJobID = jobID
		}

		for _, match := range job.Matches {
			tradieID, hasTradie := tradieProfiles[match.TradieEmail]
			if !hasTradie {
				return seedResult{}, fmt.Errorf("match tradie profile missing for %s", match.TradieEmail)
			}

			matchStatus := "suggested"
			if match.Quote != nil && match.Quote.MatchStatus != "" {
				matchStatus = match.Quote.MatchStatus
			}

			if err := ensureMatch(ctx, tx, jobID, tradieID, match.Score, match.Reason, matchStatus); err != nil {
				return seedResult{}, fmt.Errorf("ensure match for job %s: %w", job.Title, err)
			}

			if match.Quote != nil {
				if err := ensureQuote(
					ctx,
					tx,
					jobID,
					tradieID,
					match.Quote.Amount,
					match.Quote.Message,
					match.Quote.Timeline,
					match.Quote.Status,
				); err != nil {
					return seedResult{}, fmt.Errorf("ensure quote for job %s: %w", job.Title, err)
				}
				totalQuotes++
			}
		}

		for _, review := range job.Reviews {
			reviewCustomerID, hasCustomer := customerProfiles[review.CustomerEmail]
			if !hasCustomer {
				return seedResult{}, fmt.Errorf("review customer profile missing for %s", review.CustomerEmail)
			}

			reviewTradieID, hasTradie := tradieProfiles[review.TradieEmail]
			if !hasTradie {
				return seedResult{}, fmt.Errorf("review tradie profile missing for %s", review.TradieEmail)
			}

			if err := ensureReview(
				ctx,
				tx,
				jobID,
				reviewCustomerID,
				reviewTradieID,
				review.Rating,
				review.Title,
				review.Comment,
				review.Status,
			); err != nil {
				return seedResult{}, fmt.Errorf("ensure review for job %s: %w", job.Title, err)
			}
			totalReviews++
		}
	}

	if err := insertAdminAction(ctx, tx, adminUserID, "seed.demo", "system", "demo-seed", "expanded demo data refreshed"); err != nil {
		return seedResult{}, fmt.Errorf("insert seed admin action: %w", err)
	}

	return seedResult{
		AdminEmail:         cfg.AdminEmail,
		AdminPassword:      cfg.AdminPassword,
		CustomerEmail:      cfg.CustomerEmail,
		CustomerPassword:   cfg.CustomerPassword,
		TradieEmail:        cfg.TradieEmail,
		TradiePassword:     cfg.TradiePassword,
		TradieProfileID:    tradieProfiles[cfg.TradieEmail],
		PendingTradieEmail: pendingTradieEmail,
		PendingTradieID:    tradieProfiles[pendingTradieEmail],
		CompletedJobID:     completedJobID,
		OpenJobID:          openJobID,
		AcceptedQuoteJobID: completedJobID,
		TotalTradies:       len(tradies),
		TotalJobs:          totalJobs,
		TotalQuotes:        totalQuotes,
		TotalReviews:       totalReviews,
	}, nil
}

func ensureFeatureFlagDefaults(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO app.feature_flags (key, name, description, is_enabled, scope, config_json)
		 VALUES
		   ('job_photo_ai_diagnosis', 'Job Photo AI Diagnosis', 'Photo-based issue hints in customer job flow.', FALSE, 'global', '{}'::JSONB),
		   ('ai_maintenance_planner', 'AI Maintenance Planner', 'Property-aware maintenance planning and timeline recommendations.', FALSE, 'global', '{}'::JSONB)
		 ON CONFLICT (key) DO NOTHING`,
	)
	if err != nil {
		return fmt.Errorf("upsert planner feature flags: %w", err)
	}
	return nil
}

func getRoleIDs(ctx context.Context, tx *sql.Tx) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, name FROM app.roles`)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	roleIDs := map[string]int64{}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, fmt.Errorf("scan role row: %w", err)
		}
		roleIDs[strings.ToLower(name)] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate role rows: %w", err)
	}

	required := []string{"admin", "customer", "tradie"}
	for _, name := range required {
		if _, ok := roleIDs[name]; !ok {
			return nil, fmt.Errorf("required role not found: %s", name)
		}
	}
	return roleIDs, nil
}

func ensureUserWithRole(ctx context.Context, tx *sql.Tx, email, password string, roleID int64) (int64, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("generate password hash: %w", err)
	}

	var userID int64
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO app.users (email, password_hash)
		 VALUES ($1, $2)
		 ON CONFLICT (email) DO UPDATE
		 SET password_hash = EXCLUDED.password_hash,
		     updated_at = NOW()
		 RETURNING id`,
		normalizedEmail,
		string(passwordHash),
	).Scan(&userID); err != nil {
		return 0, fmt.Errorf("upsert user: %w", err)
	}

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO app.user_roles (user_id, role_id)
		 VALUES ($1, $2)
		 ON CONFLICT (user_id) DO UPDATE
		 SET role_id = EXCLUDED.role_id`,
		userID,
		roleID,
	); err != nil {
		return 0, fmt.Errorf("upsert user role: %w", err)
	}

	return userID, nil
}

func ensureCustomerProfile(ctx context.Context, tx *sql.Tx, userID int64, firstName, lastName, phone, suburb, postcode string) (string, error) {
	var profileID string
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO app.customer_profiles (user_id, first_name, last_name, phone, suburb, postcode)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id) DO UPDATE
		 SET first_name = EXCLUDED.first_name,
		     last_name = EXCLUDED.last_name,
		     phone = EXCLUDED.phone,
		     suburb = EXCLUDED.suburb,
		     postcode = EXCLUDED.postcode,
		     updated_at = NOW()
		 RETURNING id`,
		userID,
		firstName,
		lastName,
		phone,
		suburb,
		postcode,
	).Scan(&profileID); err != nil {
		return "", fmt.Errorf("upsert customer profile: %w", err)
	}

	return profileID, nil
}

func ensureTradieProfile(ctx context.Context, tx *sql.Tx, input tradieProfileInput) (string, error) {
	var profileID string
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO app.tradie_profiles (
			user_id, business_name, description, phone, website, verification_status, is_featured
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE
		SET business_name = EXCLUDED.business_name,
		    description = EXCLUDED.description,
		    phone = EXCLUDED.phone,
		    website = EXCLUDED.website,
		    verification_status = EXCLUDED.verification_status,
		    is_featured = EXCLUDED.is_featured,
		    updated_at = NOW()
		RETURNING id`,
		input.UserID,
		input.BusinessName,
		input.Description,
		input.Phone,
		input.Website,
		input.VerificationStatus,
		input.IsFeatured,
	).Scan(&profileID); err != nil {
		return "", fmt.Errorf("upsert tradie profile: %w", err)
	}

	return profileID, nil
}

func getCategoryIDBySlug(ctx context.Context, tx *sql.Tx, slug string) (int64, error) {
	var categoryID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM app.categories WHERE slug = $1`, slug).Scan(&categoryID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("category not found for slug %q; run migrations first", slug)
		}
		return 0, fmt.Errorf("get category by slug %q: %w", slug, err)
	}
	return categoryID, nil
}

func getCategoryIDsBySlug(ctx context.Context, tx *sql.Tx, slugs []string) (map[string]int64, error) {
	result := make(map[string]int64, len(slugs))
	for _, slug := range slugs {
		categoryID, err := getCategoryIDBySlug(ctx, tx, slug)
		if err != nil {
			return nil, err
		}
		result[slug] = categoryID
	}
	return result, nil
}

func categoryIDsForSlugs(slugs []string, categoryIDs map[string]int64) ([]int64, error) {
	result := make([]int64, 0, len(slugs))
	for _, slug := range slugs {
		categoryID, ok := categoryIDs[slug]
		if !ok {
			return nil, fmt.Errorf("category slug not found: %s", slug)
		}
		result = append(result, categoryID)
	}
	return result, nil
}

func replaceTradieCategories(ctx context.Context, tx *sql.Tx, tradieID string, categoryIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM app.tradie_categories WHERE tradie_id = $1`, tradieID); err != nil {
		return fmt.Errorf("clear tradie categories: %w", err)
	}

	for _, categoryID := range categoryIDs {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO app.tradie_categories (tradie_id, category_id) VALUES ($1, $2)`,
			tradieID,
			categoryID,
		); err != nil {
			return fmt.Errorf("insert tradie category mapping: %w", err)
		}
	}

	return nil
}

type serviceArea struct {
	City     string
	Postcode string
}

func replaceServiceAreas(ctx context.Context, tx *sql.Tx, tradieID string, areas []serviceArea) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM app.service_areas WHERE tradie_id = $1`, tradieID); err != nil {
		return fmt.Errorf("clear service areas: %w", err)
	}

	for _, area := range areas {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO app.service_areas (tradie_id, city, postcode) VALUES ($1, $2, $3)`,
			tradieID,
			area.City,
			area.Postcode,
		); err != nil {
			return fmt.Errorf("insert service area: %w", err)
		}
	}

	return nil
}

type jobInput struct {
	CustomerID    string
	CategoryID    int64
	Title         string
	Description   string
	Urgency       string
	PreferredTime string
	Suburb        string
	Postcode      string
	BudgetMin     float64
	BudgetMax     float64
	PropertyType  string
	Status        string
}

func ensureJob(ctx context.Context, tx *sql.Tx, input jobInput) (string, error) {
	var existingID string
	err := tx.QueryRowContext(
		ctx,
		`SELECT id
		 FROM app.jobs
		 WHERE customer_id = $1 AND title = $2
		 ORDER BY created_at DESC
		 LIMIT 1`,
		input.CustomerID,
		input.Title,
	).Scan(&existingID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("lookup job: %w", err)
	}

	if errors.Is(err, sql.ErrNoRows) {
		var createdID string
		if err := tx.QueryRowContext(
			ctx,
			`INSERT INTO app.jobs (
				customer_id, category_id, title, description, urgency, preferred_time,
				suburb, postcode, budget_min, budget_max, property_type, status
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id`,
			input.CustomerID,
			input.CategoryID,
			input.Title,
			input.Description,
			input.Urgency,
			input.PreferredTime,
			input.Suburb,
			input.Postcode,
			input.BudgetMin,
			input.BudgetMax,
			input.PropertyType,
			input.Status,
		).Scan(&createdID); err != nil {
			return "", fmt.Errorf("insert job: %w", err)
		}
		return createdID, nil
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE app.jobs
		 SET category_id = $2,
		     description = $3,
		     urgency = $4,
		     preferred_time = $5,
		     suburb = $6,
		     postcode = $7,
		     budget_min = $8,
		     budget_max = $9,
		     property_type = $10,
		     status = $11,
		     updated_at = NOW()
		 WHERE id = $1`,
		existingID,
		input.CategoryID,
		input.Description,
		input.Urgency,
		input.PreferredTime,
		input.Suburb,
		input.Postcode,
		input.BudgetMin,
		input.BudgetMax,
		input.PropertyType,
		input.Status,
	); err != nil {
		return "", fmt.Errorf("update job: %w", err)
	}

	return existingID, nil
}

func ensureMatch(ctx context.Context, tx *sql.Tx, jobID, tradieID string, score int, reason, status string) error {
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO app.job_matches (job_id, tradie_id, match_score, match_reason, status)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (job_id, tradie_id) DO UPDATE
		 SET match_score = EXCLUDED.match_score,
		     match_reason = EXCLUDED.match_reason,
		     status = EXCLUDED.status,
		     updated_at = NOW()`,
		jobID,
		tradieID,
		score,
		reason,
		status,
	); err != nil {
		return fmt.Errorf("upsert job match: %w", err)
	}
	return nil
}

func ensureQuote(ctx context.Context, tx *sql.Tx, jobID, tradieID string, amount float64, message, timeline, status string) error {
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO app.quotes (job_id, tradie_id, amount, message, estimated_timeline, status)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (job_id, tradie_id) DO UPDATE
		 SET amount = EXCLUDED.amount,
		     message = EXCLUDED.message,
		     estimated_timeline = EXCLUDED.estimated_timeline,
		     status = EXCLUDED.status,
		     updated_at = NOW()`,
		jobID,
		tradieID,
		amount,
		message,
		timeline,
		status,
	); err != nil {
		return fmt.Errorf("upsert quote: %w", err)
	}
	return nil
}

func ensureReview(ctx context.Context, tx *sql.Tx, jobID, customerID, tradieID string, rating int, title, comment, status string) error {
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO app.reviews (job_id, customer_id, tradie_id, rating, title, comment, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (job_id, customer_id, tradie_id) DO UPDATE
		 SET rating = EXCLUDED.rating,
		     title = EXCLUDED.title,
		     comment = EXCLUDED.comment,
		     status = EXCLUDED.status,
		     updated_at = NOW()`,
		jobID,
		customerID,
		tradieID,
		rating,
		title,
		comment,
		status,
	); err != nil {
		return fmt.Errorf("upsert review: %w", err)
	}
	return nil
}

func insertAdminAction(ctx context.Context, tx *sql.Tx, adminUserID int64, actionType, targetType, targetID, details string) error {
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO app.admin_actions (admin_user_id, action_type, target_type, target_id, details)
		 VALUES ($1, $2, $3, $4, $5)`,
		adminUserID,
		actionType,
		targetType,
		targetID,
		details,
	); err != nil {
		return fmt.Errorf("insert admin action: %w", err)
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
