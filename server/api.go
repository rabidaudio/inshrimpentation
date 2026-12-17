package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rabidaudio/api"
	"github.com/rabidaudio/inshrimpentation/database"
)

func apiBuilder(r chi.Router) {
	r.Get("/measurements/live", GetLiveMeasurements)
	r.Get("/measurements", GetMeasurements)
	r.Get("/alerts", GetAlerts)
}

func GetLiveMeasurements(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	mfn := ctx.Value("MeasureFn").(MeasureFn)

	mm, err := mfn(ctx)
	if err != nil {
		api.RespondBadFormat(w, err)
		return
	}
	api.RespondPage(w, mm, nil, "READ")
}

func GetMeasurements(w http.ResponseWriter, r *http.Request) {
	db := database.GetDB(r.Context())

	t := database.MeasurementType(r.URL.Query().Get("type"))
	if t == "" {
		api.RespondBadFormat(w, fmt.Errorf("query param `type` required"))
		return
	}
	trange, err := getTimeRangeFromQuery(r)
	if err != nil {
		api.RespondBadFormat(w, err)
		return
	}
	pr, err := getPageReq(r)
	if err != nil {
		api.RespondBadFormat(w, err)
		return
	}
	mm, err := db.GetMeasurements(r.Context(), t, trange, pr)
	if err != nil {
		api.RespondError(w, err)
		return
	}
	status := "FOUND"
	if len(mm) == 0 {
		status = "NOT_FOUND"
	}
	api.RespondPage(w, mm, nil, status)
}

func GetAlerts(w http.ResponseWriter, r *http.Request) {
	db := database.GetDB(r.Context())

	all := false
	if r.URL.Query().Has("all") {
		p, err := strconv.ParseBool(r.URL.Query().Get("all"))
		if err != nil {
			api.RespondBadFormat(w, err)
			return
		}
		all = p
	}
	trange, err := getTimeRangeFromQuery(r)
	if err != nil {
		api.RespondBadFormat(w, err)
		return
	}
	pr, err := getPageReq(r)
	if err != nil {
		api.RespondBadFormat(w, err)
		return
	}
	mm, err := db.GetAlerts(r.Context(), all, trange, pr)
	if err != nil {
		api.RespondError(w, err)
		return
	}
	status := "FOUND"
	if len(mm) == 0 {
		status = "NOT_FOUND"
	}
	pag := api.Pagination{
		Page:    pr.Offset / pr.Limit,
		PerPage: pr.Limit,
	}
	api.RespondPage(w, mm, &pag, status)
}

func getTimeRangeFromQuery(r *http.Request) ([2]time.Time, error) {
	trange := database.AllTimeRange()
	if r.URL.Query().Has("start") {
		t, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("start"))
		if err != nil {
			return trange, fmt.Errorf("invalid query param `start`: %w", err)
		}
		trange[0] = t
	}
	if r.URL.Query().Has("end") {
		t, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("end"))
		if err != nil {
			return trange, fmt.Errorf("invalid query param `end`: %w", err)
		}
		trange[1] = t
	}
	return trange, nil
}

func getPageReq(r *http.Request) (*database.PageReq, error) {
	pr := database.PageReq{Limit: 200, Offset: 0}
	if r.URL.Query().Has("per_page") {
		pp, err := strconv.ParseInt(r.URL.Query().Get("per_page"), 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid query param `per_page`: %w", err)
		}
		if pp < 0 || pp > 200 {
			return nil, fmt.Errorf("invalid query param `per_page`: %d is outside bounds 0..200", pp)
		}
		pr.Limit = int(pp)
	}
	pr.Offset = 0
	if r.URL.Query().Has("page") {
		p, err := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid query param `page`: %w", err)
		}
		if p < 0 {
			return nil, fmt.Errorf("invalid query param `page`: must be postitive (was %v)", p)
		}
		pr.Offset = pr.Limit * int(p)
	}
	return &pr, nil
}
