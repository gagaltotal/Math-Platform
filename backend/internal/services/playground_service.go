package services

import (
	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/services/mathengine"
)

type PlaygroundService struct {
	repo *repository.UploadRepository
}

func NewPlaygroundService(repo *repository.UploadRepository) *PlaygroundService {
	return &PlaygroundService{repo: repo}
}

type EvaluateResult struct {
	Expression string            `json:"expression"`
	Result     *float64          `json:"result,omitempty"`
	Plot       []mathengine.Point `json:"plot,omitempty"`
}

// Evaluate mengevaluasi ekspresi. Jika ekspresi mengandung variabel "x" dan
// diminta plot, juga menghasilkan titik-titik grafik. Riwayat dicatat
// (opsional, boleh gagal diam-diam) untuk fitur "riwayat saya" di masa depan.
func (s *PlaygroundService) Evaluate(expression string, userID *uint64, withPlot bool, xMin, xMax float64) (*EvaluateResult, error) {
	result := &EvaluateResult{Expression: expression}

	value, err := mathengine.Evaluate(expression, map[string]float64{"x": 0})
	if err == nil {
		result.Result = &value
	}

	if withPlot {
		points, plotErr := mathengine.EvaluatePlot(expression, xMin, xMax, 300)
		if plotErr == nil {
			result.Plot = points
		} else if err != nil {
			// jika evaluasi biasa & plot dua-duanya gagal, baru kita anggap error total
			return nil, plotErr
		}
	} else if err != nil {
		return nil, err
	}

	if s.repo != nil {
		resultText := ""
		if result.Result != nil {
			resultText = formatFloat(*result.Result)
		}
		_ = s.repo.SavePlaygroundHistory(&models.PlaygroundHistory{
			UserID:     userID,
			Expression: truncate(expression, 500),
			ResultText: &resultText,
		})
	}

	return result, nil
}

func (s *PlaygroundService) Derivative(expression string, at float64) (float64, error) {
	return mathengine.Derivative(expression, at)
}

func (s *PlaygroundService) Integral(expression string, a, b float64) (float64, error) {
	return mathengine.Integral(expression, a, b, 1000)
}

func formatFloat(f float64) string {
	return trimTrailingZeros(f)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
