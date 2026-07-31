package utils

import (
	"encoding/xml"
	"net/http"
)

// XMLErrorResponse defines the structure of an error response in XML format.
type XMLErrorResponse struct {
	XMLName   xml.Name `xml:"Error"`
	Code      int      `xml:"Code"`
	Message   string   `xml:"Message"`
	Resource  string   `xml:"Resource"`
	RequestId string   `xml:"RequestId"`
}

// WriteXMLError sends an XML-formatted error response to the client.
func WriteXMLError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(statusCode)

	errResponse := XMLErrorResponse{
		Code:    statusCode,
		Message: message,
	}

	// Attempt to encode and send the error response in XML format
	if err := xml.NewEncoder(w).Encode(errResponse); err != nil {
		http.Error(w, "Error encoding XML response", http.StatusInternalServerError)
	}
}
