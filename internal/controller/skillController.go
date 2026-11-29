package controller

import (
	"database/sql"

	"github.com/BUIHUUHAIDANG/freelance_market/internal/model"
	"github.com/gin-gonic/gin"
)

// GetAllSkills godoc
// @Summary List skills
// @Description Returns all available skills.
// @Tags skills
// @Produce json
// @Success 201 {object} model.SkillListRespond
// @Failure 500 {object} model.Fail
// @Router /skills [get]
func GetAllSkills(db *sql.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		listSkill := make([]model.SkillRespond, 0)
		query := `SELECT * FROM skill`
		rows, err := db.QueryContext(ctx.Request.Context(), query)
		if err != nil {
			ctx.JSON(500, model.Fail{
				Error: err.Error(),
			})
			return
		}
		for rows.Next() {
			var skill model.SkillRespond
			rows.Scan(&skill.SkillId, &skill.SkillName)
			listSkill = append(listSkill, skill)
			if err := rows.Err(); err != nil {
				ctx.JSON(500, model.Fail{
					Error: err.Error(),
				})
				return
			}
		}
		ctx.JSON(201, model.SkillListRespond{
			Data: listSkill,
		})
	}
}
