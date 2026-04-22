package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/kwasek404/warehouse-mcp/internal/api"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	apiURL := os.Getenv("WAREHOUSE_API_URL")
	apiToken := os.Getenv("WAREHOUSE_API_TOKEN")
	if apiURL == "" || apiToken == "" {
		log.Fatal("WAREHOUSE_API_URL and WAREHOUSE_API_TOKEN must be set")
	}

	client := api.NewClient(apiURL, apiToken)

	server := mcp.NewServer(&mcp.Implementation{Name: "warehouse", Version: "v1.0.0"}, nil)

	registerTools(server, client)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func ok(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fail(err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, nil, nil
}

func fail(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("error: %v", err)}},
	}, nil, nil
}

func registerTools(s *mcp.Server, c *api.Client) {
	type ListBoxesInput struct {
		ParentID *string `json:"parent_id,omitempty" jsonschema:"optional. Use 'null' (literal string) for root boxes, a box UUID for children, or omit for all boxes."`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "list_boxes", Description: "List boxes. Filter by parent_id: omit = all, 'null' = root only, UUID = children of that box."}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListBoxesInput) (*mcp.CallToolResult, any, error) {
		boxes, err := c.ListBoxes(in.ParentID)
		if err != nil {
			return fail(err)
		}
		return ok(boxes)
	})

	type GetBoxInput struct {
		ID string `json:"id" jsonschema:"the box UUID"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "get_box", Description: "Get a box by ID including its items."}, func(ctx context.Context, _ *mcp.CallToolRequest, in GetBoxInput) (*mcp.CallToolResult, any, error) {
		box, err := c.GetBox(in.ID)
		if err != nil {
			return fail(err)
		}
		return ok(box)
	})

	type CreateBoxInput struct {
		Label       string  `json:"label" jsonschema:"required box label"`
		ParentID    *string `json:"parent_id,omitempty" jsonschema:"optional parent box UUID for nesting"`
		Description *string `json:"description,omitempty" jsonschema:"optional description"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "create_box", Description: "Create a new box."}, func(ctx context.Context, _ *mcp.CallToolRequest, in CreateBoxInput) (*mcp.CallToolResult, any, error) {
		box, err := c.CreateBox(in.Label, in.ParentID, in.Description)
		if err != nil {
			return fail(err)
		}
		return ok(box)
	})

	type UpdateBoxInput struct {
		ID          string  `json:"id" jsonschema:"box UUID"`
		Label       *string `json:"label,omitempty" jsonschema:"new label"`
		Description *string `json:"description,omitempty" jsonschema:"new description, or null to clear"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "update_box", Description: "Update a box label or description."}, func(ctx context.Context, _ *mcp.CallToolRequest, in UpdateBoxInput) (*mcp.CallToolResult, any, error) {
		fields := map[string]any{}
		if in.Label != nil {
			fields["label"] = *in.Label
		}
		if in.Description != nil {
			fields["description"] = in.Description
		}
		box, err := c.UpdateBox(in.ID, fields)
		if err != nil {
			return fail(err)
		}
		return ok(box)
	})

	type DeleteBoxInput struct {
		ID string `json:"id" jsonschema:"box UUID (box must be empty)"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "delete_box", Description: "Delete a box. Fails if the box still contains items."}, func(ctx context.Context, _ *mcp.CallToolRequest, in DeleteBoxInput) (*mcp.CallToolResult, any, error) {
		if err := c.DeleteBox(in.ID); err != nil {
			return fail(err)
		}
		return ok(map[string]string{"status": "deleted"})
	})

	type ListItemsInput struct {
		Q     *string `json:"q,omitempty" jsonschema:"optional full-text search query"`
		BoxID *string `json:"box_id,omitempty" jsonschema:"optional box UUID filter, or 'null' for unboxed items"`
		Tags  *string `json:"tags,omitempty" jsonschema:"optional comma-separated tags filter"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "list_items", Description: "List or search items. Supports full-text search (q), box filter (box_id), and tag filter (tags)."}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListItemsInput) (*mcp.CallToolResult, any, error) {
		items, err := c.ListItems(in.Q, in.BoxID, in.Tags)
		if err != nil {
			return fail(err)
		}
		return ok(items)
	})

	type GetItemInput struct {
		ID string `json:"id" jsonschema:"item UUID"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "get_item", Description: "Get an item by ID including its active checkouts."}, func(ctx context.Context, _ *mcp.CallToolRequest, in GetItemInput) (*mcp.CallToolResult, any, error) {
		item, err := c.GetItem(in.ID)
		if err != nil {
			return fail(err)
		}
		return ok(item)
	})

	type CreateItemInput struct {
		Name        string  `json:"name" jsonschema:"required item name"`
		Description *string `json:"description,omitempty" jsonschema:"optional description"`
		Quantity    *int    `json:"quantity,omitempty" jsonschema:"quantity, defaults to 1"`
		BoxID       *string `json:"box_id,omitempty" jsonschema:"optional box UUID to place the item in"`
		Tags        *string `json:"tags,omitempty" jsonschema:"optional comma-separated tags (e.g. 'electronics,tools')"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "create_item", Description: "Create a new item."}, func(ctx context.Context, _ *mcp.CallToolRequest, in CreateItemInput) (*mcp.CallToolResult, any, error) {
		qty := 1
		if in.Quantity != nil {
			qty = *in.Quantity
		}
		item, err := c.CreateItem(in.Name, in.Description, qty, in.BoxID, nil, in.Tags)
		if err != nil {
			return fail(err)
		}
		return ok(item)
	})

	type UpdateItemInput struct {
		ID          string  `json:"id" jsonschema:"item UUID"`
		Name        *string `json:"name,omitempty" jsonschema:"new name"`
		Description *string `json:"description,omitempty" jsonschema:"new description or null to clear"`
		Quantity    *int    `json:"quantity,omitempty" jsonschema:"new quantity"`
		BoxID       *string `json:"box_id,omitempty" jsonschema:"new box UUID or null to unbox"`
		Tags        *string `json:"tags,omitempty" jsonschema:"new tags or null to clear"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "update_item", Description: "Update an item's fields."}, func(ctx context.Context, _ *mcp.CallToolRequest, in UpdateItemInput) (*mcp.CallToolResult, any, error) {
		fields := map[string]any{}
		if in.Name != nil {
			fields["name"] = *in.Name
		}
		if in.Description != nil {
			fields["description"] = in.Description
		}
		if in.Quantity != nil {
			fields["quantity"] = *in.Quantity
		}
		if in.BoxID != nil {
			fields["box_id"] = in.BoxID
		}
		if in.Tags != nil {
			fields["tags"] = in.Tags
		}
		item, err := c.UpdateItem(in.ID, fields)
		if err != nil {
			return fail(err)
		}
		return ok(item)
	})

	type DeleteItemInput struct {
		ID string `json:"id" jsonschema:"item UUID"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "delete_item", Description: "Delete an item. Any checkout history is removed."}, func(ctx context.Context, _ *mcp.CallToolRequest, in DeleteItemInput) (*mcp.CallToolResult, any, error) {
		if err := c.DeleteItem(in.ID); err != nil {
			return fail(err)
		}
		return ok(map[string]string{"status": "deleted"})
	})

	type ListCheckoutsInput struct{}
	mcp.AddTool(s, &mcp.Tool{Name: "list_checkouts", Description: "List all currently active (not yet returned) checkouts."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ ListCheckoutsInput) (*mcp.CallToolResult, any, error) {
		checkouts, err := c.ListCheckouts()
		if err != nil {
			return fail(err)
		}
		return ok(checkouts)
	})

	type CheckoutInput struct {
		ItemID   string  `json:"item_id" jsonschema:"item UUID to check out"`
		Quantity *int    `json:"quantity,omitempty" jsonschema:"quantity to check out, defaults to 1"`
		Reason   *string `json:"reason,omitempty" jsonschema:"optional reason for checkout"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "checkout_item", Description: "Check out an item (decreases its available quantity)."}, func(ctx context.Context, _ *mcp.CallToolRequest, in CheckoutInput) (*mcp.CallToolResult, any, error) {
		qty := 1
		if in.Quantity != nil {
			qty = *in.Quantity
		}
		checkout, err := c.Checkout(in.ItemID, qty, in.Reason)
		if err != nil {
			return fail(err)
		}
		return ok(checkout)
	})

	type ReturnInput struct {
		CheckoutID       string `json:"checkout_id" jsonschema:"checkout UUID to return"`
		ReturnedQuantity *int   `json:"returned_quantity,omitempty" jsonschema:"optional quantity returned, defaults to full checked-out quantity"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "return_checkout", Description: "Return a previously checked-out item (restores quantity)."}, func(ctx context.Context, _ *mcp.CallToolRequest, in ReturnInput) (*mcp.CallToolResult, any, error) {
		checkout, err := c.Return(in.CheckoutID, in.ReturnedQuantity)
		if err != nil {
			return fail(err)
		}
		return ok(checkout)
	})
}
