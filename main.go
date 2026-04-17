package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
	"math"
	"github.com/google/uuid"
	
	
)

// Structs
type Name struct {
	Name string `json:"name"`
} 

// Struct, for modelling te expected response format
type Profile struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Gender string `json:"gender"`
	GenderProbability float64 `json:"gender_probability"`
	SampleSize int `json:"sample_size"`
	Age int `json:"age"`
	AgeGroup string `json:"age_group"`
	CountryId string `json:"country_id"`
	CountryProbability  float64 `json:"country_probability"`
	CreatedAt time.Time `"json:created_at"`
}

// Response struct final
type Response struct {
	Status string `json:"status"`
	Data Profile `json:"data"`
}



// Helper functions
// Write Error as response in JSON format
func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "error",
		"message": message,
	})
}


// Write 200 Response wit payload 
func writeSuccessResponse(w http.ResponseWriter, userProfile *Profile) {
	successPayload := Response {
		Status: "success",
		Data: *userProfile,
	}
	// Send Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(successPayload); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}

}



// Perform GET request to all te required API endpoints
//	Genderize: https://api.genderize.io?name={name}
//	Agify: https://api.agify.io?name={name}
//	Nationalize: https://api.nationalize.io?name={name}


func makeRequest(w http.ResponseWriter, r *http.Request, userPassedName string) {
	profile := &Profile{}
	endpoints := [3]string {"https://api.genderize.io", "https://api.agify.io", "https://api.nationalize.io"}
	for _, endpoint := range endpoints {
		fmt.Println(endpoint)
		params := url.Values{}
		params.Add("name", userPassedName)
		resp, err := http.Get(endpoint + "?" + params.Encode())
		if err != nil {
			fmt.Println("Unable to reac ", endpoint)
			fmt.Println("Error encoutered as follows: ", err)
			writeJSONError(w, 502, endpoint + "Failed to reach it")
			return
		}
		defer resp.Body.Close()

		// if resp.StatusCode != http.StatusOK {

		// }
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("An error occured wen processin response", err)
			writeJSONError(w, 422, endpoint + "Unprocessable Entity: Invalid type")
			return
		}
		// Unmarsal into a map
		var respmap map[string]any

		err = json.Unmarshal(body, &respmap)
		if err != nil {
			writeJSONError(w, 422, endpoint + "Unprocessable Entity: Invalid JSON")
		}

		
		mergeResponse(w, respmap, endpoint, profile)
	}
	writeSuccessResponse(w, profile)
}

func mergeResponse(w http.ResponseWriter, payload map[string]any, endpoint string, userProfile *Profile ) {


	if endpoint == "https://api.genderize.io" {
		fmt.Println("From: ", endpoint)

		// nerate uuid v7
		id, err := uuid.NewV7()
		if err != nil {
			fmt.Println("Error occured durin, issue of uuid")
			return
		}
		userProfile.ID = id.String()


		fmt.Println(payload["count"])
		if v, ok := payload["count"]; ok {
			if !ok {
				writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty ")
				return

			}
			count, ok := v.(float64)
			if !ok {
				writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
				return
			}
			
			userProfile.SampleSize = int(count)

		}

		fmt.Println(payload["gender"])
		if v, ok := payload["gender"]; ok  {
			if !ok {
				writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty")
				return
			}
			gender, ok := v.(string)
			if !ok {
				writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
				return
			}
			userProfile.Gender = gender
		}


		
		fmt.Println(payload["name"]) 
		if v, ok := payload["name"]; ok {
			if !ok {
				writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty")
				return
			}
			name, ok := v.(string)
			if !ok {
				writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
				return
			}
			userProfile.Name = name
		} 

		fmt.Println(payload["probability"]) 

		if v, ok := payload["probability"]; ok {
			if !ok {
				writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty")
				return
			}
			probability, ok := v.(float64)
			if !ok {
				writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
				return
			}
			userProfile.GenderProbability = probability
		}
	}


	if endpoint == "https://api.agify.io" {
		fmt.Println("From: ", endpoint)
		fmt.Println(payload["age"])
		if v, ok := payload["age"]; ok {
			if !ok {
				writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty")
				return
			}
			age, ok := v.(float64)
			if !ok {
				writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
				return
			}
			userProfile.Age = int(age)
			userAge := userProfile.Age
			switch {
			case userAge >= 0 && userAge <= 12:
				userProfile.AgeGroup = "child"
			case userAge >= 13 && userAge <= 19:
				userProfile.AgeGroup = "teenager"
			case userAge >= 20 && userAge <= 59:
				userProfile.AgeGroup = "adult"
			case userAge >= 60:
				userProfile.AgeGroup = "senior"
			}
		}

	}

	if endpoint == "https://api.nationalize.io" {
		fmt.Println("From: ", endpoint)


		if val, ok := payload["country"]; ok {
			countries, ok := val.([]interface{})
			if !ok {
				writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty")
				return
			} 
			// Top country has thus far been at index 0
			top_country := countries[0]
			fmt.Println(top_country)
			cmap, ok := top_country.(map[string]any)
			if !ok {
				writeJSONError(w, 400, endpoint + " returned returned Bad Request: Missing or empty")
				return
			}
			if v, ok := cmap["country_id"]; ok {
				if !ok {
					writeJSONError(w, 400, endpoint + " returnedreturned Bad Request: Missing or empty")
					return
				}
				country_id, ok := v.(string)
				if !ok {
					writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
					return
				}
				userProfile.CountryId = country_id

			}

			if v, ok := cmap["probability"]; ok {
				
				if !ok {
					writeJSONError(w, 400, endpoint + " returned Bad Request: Missing or empty ")
					return
				}
				probability, ok := v.(float64)
				if !ok {
					writeJSONError(w, 422, endpoint + " returned Unprocessable Entity: Invalid type")
					return
				}
				userProfile.CountryProbability = math.Round(probability * 100) / 100
			} 
			userProfile.CreatedAt = time.Now().UTC()


		}
		
	}

} 




// Endpoints Handle functions

func landingPageHandle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "The Eagle has landed 🦅",
	})

}



func profileHandle(w http.ResponseWriter, r *http.Request) {
	var userPassedName Name
	
	if r.Method != http.MethodPost {
		writeJSONError(w, 405, "Method not allowed")
		return
	}
	err := json.NewDecoder(r.Body).Decode(&userPassedName)
	if err != nil {
		writeJSONError(w, 400, "Invalid JSON")
		return
	}
	r.Body.Close()

	if userPassedName.Name == "" {
		writeJSONError(w, 400, "Bad Request: Missing or empty name")
		return
	}
	if _, err := strconv.Atoi(userPassedName.Name); err == nil {
		writeJSONError(w, 422,  "Unprocessable Entity: Invalid type")
		return
	}
	makeRequest(w, r, userPassedName.Name)
	
}


func main() {
    fmt.Println("Server started on :8080...")
    http.HandleFunc("/", landingPageHandle)
    http.HandleFunc("/api/profiles", profileHandle)
    port := os.Getenv("PORT")
    if port == "" {
		port = "8080"
	}
    log.Fatal(http.ListenAndServe(":"+port, nil))
}
 
