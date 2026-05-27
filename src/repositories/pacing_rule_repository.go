package repositories

import (
	"database/sql"
	"fmt"

	"pacing-service/src/models"
)

type PacingRuleRepository struct {
	db *sql.DB
}

func NewPacingRuleRepository(db *sql.DB) *PacingRuleRepository {
	return &PacingRuleRepository{db: db}
}

func (r *PacingRuleRepository) Create(rule *models.PacingRule) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO pacing_rules (name, rule_type, condition, threshold, action, priority, weight, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rule.Name, rule.RuleType, rule.Condition, rule.Threshold, rule.Action, rule.Priority, rule.Weight, rule.IsActive,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create pacing rule: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

func (r *PacingRuleRepository) GetByID(id int64) (*models.PacingRule, error) {
	rule := &models.PacingRule{}
	var isActive int
	err := r.db.QueryRow(
		`SELECT id, name, rule_type, condition, threshold, action, priority, weight, is_active FROM pacing_rules WHERE id = ?`,
		id,
	).Scan(&rule.ID, &rule.Name, &rule.RuleType, &rule.Condition, &rule.Threshold, &rule.Action, &rule.Priority, &rule.Weight, &isActive)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get pacing rule: %w", err)
	}
	rule.IsActive = isActive == 1
	return rule, nil
}

func (r *PacingRuleRepository) GetAll() ([]*models.PacingRule, error) {
	rows, err := r.db.Query(
		`SELECT id, name, rule_type, condition, threshold, action, priority, weight, is_active FROM pacing_rules ORDER BY priority DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query pacing rules: %w", err)
	}
	defer rows.Close()

	var rules []*models.PacingRule
	for rows.Next() {
		rule := &models.PacingRule{}
		var isActive int
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.RuleType, &rule.Condition, &rule.Threshold, &rule.Action, &rule.Priority, &rule.Weight, &isActive); err != nil {
			return nil, fmt.Errorf("failed to scan pacing rule: %w", err)
		}
		rule.IsActive = isActive == 1
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *PacingRuleRepository) GetActiveRules() ([]*models.PacingRule, error) {
	rows, err := r.db.Query(
		`SELECT id, name, rule_type, condition, threshold, action, priority, weight, is_active FROM pacing_rules WHERE is_active = 1 ORDER BY priority DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query active pacing rules: %w", err)
	}
	defer rows.Close()

	var rules []*models.PacingRule
	for rows.Next() {
		rule := &models.PacingRule{}
		var isActive int
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.RuleType, &rule.Condition, &rule.Threshold, &rule.Action, &rule.Priority, &rule.Weight, &isActive); err != nil {
			return nil, fmt.Errorf("failed to scan pacing rule: %w", err)
		}
		rule.IsActive = isActive == 1
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *PacingRuleRepository) Update(rule *models.PacingRule) error {
	_, err := r.db.Exec(
		`UPDATE pacing_rules SET name = ?, rule_type = ?, condition = ?, threshold = ?, action = ?, priority = ?, weight = ?, is_active = ? WHERE id = ?`,
		rule.Name, rule.RuleType, rule.Condition, rule.Threshold, rule.Action, rule.Priority, rule.Weight, rule.IsActive, rule.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update pacing rule: %w", err)
	}
	return nil
}

func (r *PacingRuleRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM pacing_rules WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete pacing rule: %w", err)
	}
	return nil
}
