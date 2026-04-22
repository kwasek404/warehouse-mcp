package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Client struct {
	base  string
	token string
	http  *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{base: baseURL, token: token, http: &http.Client{}}
}

func (c *Client) do(method, path string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.base+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var errBody struct {
			Error string `json:"error"`
		}
		if jsonErr := json.Unmarshal(respBytes, &errBody); jsonErr == nil && errBody.Error != "" {
			return fmt.Errorf("%s", errBody.Error)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	if out != nil {
		return json.Unmarshal(respBytes, out)
	}
	return nil
}

func (c *Client) ListBoxes(parentID *string) ([]Box, error) {
	path := "/boxes"
	if parentID != nil {
		path += "?parent_id=" + url.QueryEscape(*parentID)
	}
	var result []Box
	return result, c.do("GET", path, nil, &result)
}

func (c *Client) GetBox(id string) (*BoxWithItems, error) {
	var result BoxWithItems
	return &result, c.do("GET", "/boxes/"+id, nil, &result)
}

func (c *Client) CreateBox(label string, parentID, description *string) (*Box, error) {
	body := map[string]any{"label": label, "parent_id": parentID, "description": description}
	var result Box
	return &result, c.do("POST", "/boxes", body, &result)
}

func (c *Client) UpdateBox(id string, fields map[string]any) (*Box, error) {
	var result Box
	return &result, c.do("PUT", "/boxes/"+id, fields, &result)
}

func (c *Client) DeleteBox(id string) error {
	return c.do("DELETE", "/boxes/"+id, nil, nil)
}

func (c *Client) ListItems(q, boxID, tags *string) ([]Item, error) {
	params := url.Values{}
	if q != nil && *q != "" {
		params.Set("q", *q)
	}
	if boxID != nil {
		params.Set("box_id", *boxID)
	}
	if tags != nil && *tags != "" {
		params.Set("tags", *tags)
	}
	path := "/items"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	var result []Item
	return result, c.do("GET", path, nil, &result)
}

func (c *Client) GetItem(id string) (*ItemWithCheckouts, error) {
	var result ItemWithCheckouts
	return &result, c.do("GET", "/items/"+id, nil, &result)
}

func (c *Client) CreateItem(name string, description *string, quantity int, boxID, photoURL, tags *string) (*Item, error) {
	body := map[string]any{
		"name":        name,
		"description": description,
		"quantity":    quantity,
		"box_id":      boxID,
		"photo_url":   photoURL,
		"tags":        tags,
	}
	var result Item
	return &result, c.do("POST", "/items", body, &result)
}

func (c *Client) UpdateItem(id string, fields map[string]any) (*Item, error) {
	var result Item
	return &result, c.do("PUT", "/items/"+id, fields, &result)
}

func (c *Client) DeleteItem(id string) error {
	return c.do("DELETE", "/items/"+id, nil, nil)
}

func (c *Client) ListCheckouts() ([]CheckoutWithItem, error) {
	var result []CheckoutWithItem
	return result, c.do("GET", "/checkouts", nil, &result)
}

func (c *Client) Checkout(itemID string, quantity int, reason *string) (*Checkout, error) {
	body := map[string]any{"item_id": itemID, "quantity": quantity, "reason": reason}
	var result Checkout
	return &result, c.do("POST", "/checkouts", body, &result)
}

func (c *Client) Return(checkoutID string, returnedQuantity *int) (*Checkout, error) {
	body := map[string]any{}
	if returnedQuantity != nil {
		body["returned_quantity"] = *returnedQuantity
	}
	var result Checkout
	return &result, c.do("PUT", "/checkouts/"+checkoutID+"/return", body, &result)
}
