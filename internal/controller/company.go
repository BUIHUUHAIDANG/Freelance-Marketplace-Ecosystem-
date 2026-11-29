package controller

import (
	"database/sql"

	"github.com/BUIHUUHAIDANG/freelance_market/internal/model"
	"github.com/gin-gonic/gin"
)

// ListAllCompany godoc
// @Summary List companies
// @Description Returns all companies and their locations.
// @Tags companies
// @Produce json
// @Success 201 {object} model.ListCompanies
// @Failure 500 {object} model.Fail
// @Router /companies [get]
func ListAllCompany(db *sql.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ListCompany := make([]model.CompanyRespond, 0)
		query := `SELECT * FROM company`
		rows, err := db.QueryContext(ctx.Request.Context(), query)
		if err != nil {
			ctx.JSON(500, model.Fail{
				Error: err.Error(),
			})
			return
		}
		for rows.Next() {
			var company model.CompanyRespond
			rows.Scan(&company.CompanyID, &company.CompanyLocation, &company.CompanyName)
			ListCompany = append(ListCompany, company)
			if err := rows.Err(); err != nil {
				ctx.JSON(500, model.Fail{
					Error: err.Error(),
				})
				return
			}
		}
		ctx.JSON(201, model.ListCompanies{
			Data: ListCompany,
		})
	}
}
