package composition

import "net/http"

// openVisitReport opens the encounter's blank visit report, or answers with the open one.
func (h *HTTPHandler) openVisitReport(w http.ResponseWriter, r *http.Request) {
	c, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	d, err := h.svc.OpenVisitReport(r.Context(), c, r.PathValue("id"))
	h.writeDraft(w, r, d, err)
}

// save stores the values of the fields given (SaveDraftRequest); If-Match is the version the practitioner read.
func (h *HTTPHandler) save(w http.ResponseWriter, r *http.Request) {
	c, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	version, okVersion := ifMatch(r)
	var req struct {
		Fields []Value `json:"fields"`
	}
	if okBody := decode(w, r, &req); !okVersion || !okBody || len(req.Fields) == 0 {
		writeCode(w, http.StatusBadRequest, "invalid_request")
		return
	}
	d, err := h.svc.Save(r.Context(), c, r.PathValue("id"), req.Fields, version)
	h.writeDraft(w, r, d, err)
}
