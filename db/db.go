package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"task-1-profiles/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

// Init initializes the database connection pool.
//
func Init() error {
    ctx := context.Background()
    connString := os.Getenv("DATABASE_URL")
	log.Println(connString)
   

    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        return err
    }

    Pool, err = pgxpool.NewWithConfig(ctx, config)
    return err
}

// Close gracefully shuts down the connection pool.
func Close() {
    if Pool != nil {
        Pool.Close()
    }
}




// FindOrCreateProfile attempts to find a profile by name.
// If found, it populates the provided profile pointer with the database record.
// If not found, it inserts the provided profile into the database.
// Returns (isNewRecord bool, error).
func FindOrCreateProfile(ctx context.Context, profile *models.Profile) (bool, error) {
    // Start a transaction
    tx, err := Pool.Begin(ctx)
    if err != nil {
        return false, err
    }
    // Rollback is safe to call even if the transaction is later committed
    defer tx.Rollback(ctx)

    // find for an existing profile by name
    selectQuery := `SELECT id, name, gender, gender_probability, sample_size, age, age_group, country_id, country_probability, created_at 
                    FROM profiles WHERE name = $1`

    // Scan the result directly into the profile struct fields
    err = tx.QueryRow(ctx, selectQuery, profile.Name).Scan(
        &profile.ID,
        &profile.Name,
        &profile.Gender,
        &profile.GenderProbability,
        &profile.SampleSize,
        &profile.Age,
        &profile.AgeGroup,
        &profile.CountryId,
        &profile.CountryProbability,
        &profile.CreatedAt,
    )

    // If a row is found, commit and return false -> not a new record
    if err == nil {
        return false, tx.Commit(ctx)
    }

    // If the error is NOT "no rows found", a real database error occurred
    if !errors.Is(err, pgx.ErrNoRows) {
		log.Println("A database error occured:", err)
        return false, err
    }

    // true No existing profile found, insert the new one
    insertQuery := `INSERT INTO profiles (id, name, gender, gender_probability, sample_size, age, age_group, country_id, country_probability, created_at) 
                    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

    _, err = tx.Exec(ctx, insertQuery,
        profile.ID,
        profile.Name,
        profile.Gender,
        profile.GenderProbability,
        profile.SampleSize,
        profile.Age,
        profile.AgeGroup,
        profile.CountryId,
        profile.CountryProbability,
        profile.CreatedAt,
    )
    if err != nil {
		log.Println("A database occred, durin insertion:", err)
        return false, err 
    }

    // Insert successful, commit the transaction and return true
    return true, tx.Commit(ctx)
}




// findAndReturnProfile attempts to find a profile by id.
// If found, it populates the provided profile pointer with the database record.
// If not found, returns false and empty record.
// Returns (isNewRecord bool, error).
func FindAndReturnProfile(ctx context.Context, userUUID string) (models.Profile, bool, error) {
    var profile models.Profile

    tx, err := Pool.Begin(ctx)
    if err != nil {
        return models.Profile{}, false, err  
    }
    defer tx.Rollback(ctx)

    selectQuery := `SELECT id, name, gender, gender_probability, sample_size, 
                           age, age_group, country_id, country_probability, created_at 
                    FROM profiles WHERE id = $1`

    // Scan into individual fields
    err = tx.QueryRow(ctx, selectQuery, userUUID).Scan(
        &profile.ID,
        &profile.Name,
        &profile.Gender,
        &profile.GenderProbability,
        &profile.SampleSize,
        &profile.Age,
        &profile.AgeGroup,
        &profile.CountryId,
        &profile.CountryProbability,
        &profile.CreatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.Profile{}, false, nil   
        }
        return models.Profile{}, false, err
    }

    log.Println("Tis is wat we ot,:", profile)
    return profile, true, tx.Commit(ctx)
}


func FindProfilesByFilter(ctx context.Context, gender, countryID, ageGroup string) ([]models.Profile, error) {
    tx, err := Pool.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx)

    baseQuery := `SELECT id, name, gender, gender_probability, sample_size, 
                         age, age_group, country_id, country_probability, created_at 
                  FROM profiles WHERE 1=1`
    args := []interface{}{}
    argPos := 1

    if gender != "" {
        baseQuery += fmt.Sprintf(" AND gender = $%d", argPos)
        args = append(args, gender)
        argPos++
    }
    if countryID != "" {
        baseQuery += fmt.Sprintf(" AND country_id = $%d", argPos)
        args = append(args, countryID)
        argPos++
    }
    if ageGroup != "" {
        baseQuery += fmt.Sprintf(" AND age_group = $%d", argPos)
        args = append(args, ageGroup)
        argPos++
    }

    rows, err := tx.Query(ctx, baseQuery, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var profiles []models.Profile
    for rows.Next() {
        var p models.Profile
        err := rows.Scan(
            &p.ID,
            &p.Name,
            &p.Gender,
            &p.GenderProbability,
            &p.SampleSize,
            &p.Age,
            &p.AgeGroup,
            &p.CountryId,
            &p.CountryProbability,
            &p.CreatedAt,
        )
        if err != nil {
            return nil, err
        }
        profiles = append(profiles, p)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    // Commit the read-only transaction (optional but clean)
    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }

    return profiles, nil
}



func FindAndDeleteProfileByID(ctx context.Context, profileUUID string) (bool, error) {
	tx, err := Pool.Begin(ctx)
    if err != nil {
        return false, err
    }
    defer tx.Rollback(ctx)
	deleteQuery := `DELETE FROM profiles WHERE id = $1`
	rows, err := tx.Exec(ctx, deleteQuery, profileUUID)
	if err != nil {
		fmt.Println("DB error", err)
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		fmt.Println("DB error", err)
		return false, err
	}
	
	return rows.RowsAffected() > 0, nil 
}