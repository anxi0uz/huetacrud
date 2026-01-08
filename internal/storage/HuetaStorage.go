package storage

import (
	"context"
	"huetcrud/internal/entity"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HuetaStorage struct {
	p *pgxpool.Pool
}

func NewHuetaStorage(pp *pgxpool.Pool) *HuetaStorage {
	return &HuetaStorage{p: pp}
}

func (h *HuetaStorage) GetAllHueta() ([]entity.HuetaResponse, error) {

	rows, err := h.p.Query(context.Background(), "SELECT H.ID,H.NAME,H.DESCRIPTION,H.QUANTITY FROM huetas H")
	if err != nil {
		slog.Error(err.Error())
		return nil, err
	}

	data, err := pgx.CollectRows(rows, pgx.RowToStructByName[entity.HuetaResponse])
	if err != nil {
		slog.Error(err.Error())
		return nil, err
	}

	return data, nil
}

func (h *HuetaStorage) CreateHueta(request entity.HuetaRequest) error {

	_, err := h.p.Exec(context.Background(), "INSERT INTO huetas(name,description,quantity) values ($1,$2,$3)", request.Name, request.Description, request.Quantity)

	if err != nil {
		slog.Error(err.Error())
		return err
	}

	return nil
}

func (h *HuetaStorage) UpdateHueta(id int, r entity.HuetaRequest) error {
	_, err := h.p.Exec(context.Background(), "UPDATE huetas h SET name=$1, description=$2, quantity=$3 where id=$4", r.Name, r.Description, r.Quantity, id)

	if err != nil {
		slog.Error(err.Error())
		return err
	}

	return nil
}

func (h *HuetaStorage) DeleteHueta(id int) error {
	_, err := h.p.Exec(context.Background(), "DELETE FROM huetas where id = $1", id)

	if err != nil {
		slog.Error(err.Error())
		return err
	}
	return nil
}
