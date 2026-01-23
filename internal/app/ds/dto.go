package ds

import "time"

type MediaDTO struct {
	ID   uint   `json:"id"`
	URL  string `json:"url"`
	Type string `json:"type"`
}

type ElectrolysisDTO struct {
	ID                  uint       `json:"id"`
	Title               string     `json:"title"`
	Text                string     `json:"text"`
	ImageURL            *string    `json:"image_url"`
	BaseTime            *int       `json:"base_time"`
	BaseVoltage         *float64   `json:"base_voltage"`
	MaterialCoefficient *float64   `json:"material_coefficient"`
	Status              *bool      `json:"status"`
	MediaFiles          []MediaDTO `json:"media_files"` // Новое поле
}

type ElectrolysisCreateRequest struct {
	Title               string   `json:"title" binding:"required"`
	Text                string   `json:"text" binding:"required"`
	BaseTime            *int     `json:"base_time"`
	BaseVoltage         *float64 `json:"base_voltage"`
	MaterialCoefficient *float64 `json:"material_coefficient"`
}

type ElectrolysisUpdateRequest struct {
	Title               *string  `json:"title"`
	Text                *string  `json:"text"`
	BaseTime            *int     `json:"base_time"`
	BaseVoltage         *float64 `json:"base_voltage"`
	MaterialCoefficient *float64 `json:"material_coefficient"`
}

type ElectrOrderDTO struct {
	ID                uint                     `json:"id"`
	Status            int                      `json:"status"`
	CreationDate      time.Time                `json:"creation_date"`
	CreatorID         uint                     `json:"creator_id"`
	ModeratorID       *uint                    `json:"moderator_id"`
	FormationDate     *time.Time               `json:"formation_date"`
	CompletionDate    *time.Time               `json:"completion_date"`
	Email             *string                  `json:"email"`
	Charge            *int                     `json:"charge"`
	Temperature       *float64                 `json:"temperature"`
	ElectrolysisTime  *int                     `json:"electrolysis_time"`
	Voltage           *float64                 `json:"voltage"`
	AcidicSolution    *bool                    `json:"acidic_solution"`
	Stirring          *bool                    `json:"stirring"`
	ElectrodeDistance *float64                 `json:"electrode_distance"`
	CalculatedValue   *float64                 `json:"calculated_value"`
	CalculatedCount   int        `json:"calculated_count"`
	ElectrLinks       []ElectrolysisInOrderDTO `json:"electr_links,omitempty"`
}

type ElectrolysisInOrderDTO struct {
	ElectrolysisID      uint     `json:"electrolysis_id"`
	Title               string   `json:"title"`
	Text                string   `json:"text"`
	ImageURL            *string  `json:"image_url"`
	BaseTime            *int     `json:"base_time"`
	BaseVoltage         *float64 `json:"base_voltage"`
	MaterialCoefficient *float64 `json:"material_coefficient"`
	Description         *string  `json:"description"`
	Quantity            *int     `json:"quantity"`
	SortOrder           *int     `json:"sort_order"`
	IsPrimary           *bool    `json:"is_primary"`
}

type ElectrOrderUpdateRequest struct {
	Email             *string  `json:"email"`
	Charge            *int     `json:"charge"`
	Temperature       *float64 `json:"temperature"`
	ElectrolysisTime  *int     `json:"electrolysis_time"`
	Voltage           *float64 `json:"voltage"`
	AcidicSolution    *bool    `json:"acidic_solution"`
	Stirring          *bool    `json:"stirring"`
	ElectrodeDistance *float64 `json:"electrode_distance"`
}

type ElectrOrderResolveRequest struct {
	Action string `json:"action" binding:"required"`
}

type OrderToElectrUpdateRequest struct {
	Description *string `json:"description"`
	Quantity    *int    `json:"quantity"`
	SortOrder   *int    `json:"sort_order"`
	IsPrimary   *bool   `json:"is_primary"`
}

type CartBadgeDTO struct {
	OrderID *uint `json:"order_id"`
	Count   int   `json:"count"`
}

type UserRegisterRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserDTO struct {
	ID        uint   `json:"id"`
	FullName  string `json:"full_name"`
	Username  string `json:"username"`
	Moderator bool   `json:"moderator"`
}

type UserUpdateRequest struct {
	FullName *string `json:"full_name"`
	Username *string `json:"username"`
	Password *string `json:"password"`
}

type LoginResponse struct {
	Token string  `json:"token"`
	User  UserDTO `json:"user"`
}

type PaginatedResponse struct {
	Items interface{} `json:"items"`
	Total int64       `json:"total"`
}

type AsyncResultDTO struct {
	CalculatedValue float64 `json:"calculated_value"`
}
