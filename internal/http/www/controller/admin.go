// Copyright VirtualTam 2022, 2026
// SPDX-License-Identifier: MIT

package controller

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"github.com/virtualtam/sparklemuffin/internal/http/www/htmx"
	"github.com/virtualtam/sparklemuffin/internal/http/www/middleware"
	"github.com/virtualtam/sparklemuffin/internal/http/www/view"
	"github.com/virtualtam/sparklemuffin/pkg/session"
	"github.com/virtualtam/sparklemuffin/pkg/user"
)

// RegisterAdminHandlers registers handlers for administration operations.
func RegisterAdminHandlers(
	r *chi.Mux,
	sessionService *session.Service,
	userService *user.Service,
) {
	ac := adminController{
		sessionService: sessionService,
		userService:    userService,

		adminUserAddView:    view.New("admin/user_add.gohtml"),
		adminUserDeleteView: view.New("admin/user_delete.gohtml"),
		adminUserEditView:   view.New("admin/user_edit.gohtml"),
		adminUserListView:   view.New("admin/user_list.gohtml"),
	}

	// administration
	r.Route("/admin", func(r chi.Router) {
		r.Use(func(h http.Handler) http.Handler {
			return middleware.AdminUser(h.ServeHTTP)
		})

		r.Get("/users", ac.handleUserListView())
		r.Get("/users/add", ac.handleUserAddView())
		r.Post("/users", ac.handleUserAdd())
		r.Get("/users/{uuid}", ac.handleUserEditView())
		r.Post("/users/{uuid}", ac.handleUserEdit())
		r.Get("/users/{uuid}/delete", ac.handleUserDeleteView())
		r.Post("/users/{uuid}/delete", ac.handleUserDelete())
	})
}

type adminController struct {
	sessionService *session.Service
	userService    *user.Service

	adminUserAddView    *view.View
	adminUserDeleteView *view.View
	adminUserEditView   *view.View
	adminUserListView   *view.View
}

// handleUserListView renders the users list view.
func (ac *adminController) handleUserListView() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		viewData := view.Data{Title: "Administration"}

		users, err := ac.userService.All(ctx)
		if err != nil {
			view.PutFlashError(w, err.Error())
		} else {
			viewData.Content = users
		}

		ac.adminUserListView.Render(w, r, viewData)
	}
}

// handleUserAddView renders the user creation form.
func (ac *adminController) handleUserAddView() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		viewData := view.Data{
			Title: "Add user",
		}

		ac.adminUserAddView.Render(w, r, viewData)
	}
}

// handleUserAdd processes view.data submitted through the user creation form.
func (ac *adminController) handleUserAdd() func(w http.ResponseWriter, r *http.Request) {
	type userAddForm struct {
		Email       string `schema:"email"`
		NickName    string `schema:"nick_name"`
		DisplayName string `schema:"display_name"`
		Password    string `schema:"password"`
		IsAdmin     bool   `schema:"is_admin"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var form userAddForm
		if err := decodeForm(r, &form); err != nil {
			log.Error().Err(err).Msg("failed to parse user creation form")
			view.PutFlashError(w, err.Error())
			http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
			return
		}

		newUserFn := user.NewUser
		if form.IsAdmin {
			newUserFn = user.NewAdminUser
		}

		newUser, err := newUserFn(form.Email, form.NickName, form.DisplayName, form.Password)
		if err != nil {
			log.Error().Err(err).Msg("failed to initialize user")
			view.PutFlashError(w, userFacingError(err))
			http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
			return
		}

		if err := ac.userService.Add(ctx, newUser); err != nil {
			log.Error().Err(err).Msg("failed to persist user")
			view.PutFlashError(w, userFacingError(err))
			http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
			return
		}

		view.PutFlashSuccess(w, fmt.Sprintf("user %q has been successfully created", newUser.Email))
		http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
	}
}

// handleUserDeleteView renders the user deletion form.
//
// On an htmx request, it responds with only the form fragment, meant to be
// loaded into the user list page's delete modal. On a plain request, it
// renders the full page as usual, so the URL stays independently navigable.
func (ac *adminController) handleUserDeleteView() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userUUID := chi.URLParam(r, "uuid")

		userToDelete, err := ac.userService.ByUUID(ctx, userUUID)
		if err != nil {
			log.Error().Err(err).Msg("failed to retrieve user")
			view.RedirectOnError(w, r, r.URL.Path, err.Error())
			return
		}

		if r.Header.Get(htmx.HeaderRequest) == "true" {
			formData := map[string]any{"User": userToDelete, "InModal": true}
			if err := ac.adminUserDeleteView.RenderTemplate(w, "userDeleteForm", formData); err != nil {
				log.Error().Err(err).Msg("failed to render user delete form fragment")
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
			}
			return
		}

		viewData := view.Data{
			Title:   fmt.Sprintf("Delete user: %s", userToDelete.NickName),
			Content: userToDelete,
		}

		ac.adminUserDeleteView.Render(w, r, viewData)
	}
}

// handleUserDelete processes the user deletion form.
//
// On success:
//   - htmx request: retargets/reswaps an empty response into the user's row
//     (outerHTML), removing it, and fires a "modal:close" client-side event
//     so the user list page's delete modal closes.
//   - plain request: flash + redirect to the user list, as before.
//
// On error, it falls back to the same flash+redirect (or HX-Redirect, for
// htmx requests) behavior used throughout this file.
func (ac *adminController) handleUserDelete() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userUUID := chi.URLParam(r, "uuid")

		userToDelete, err := ac.userService.ByUUID(ctx, userUUID)
		if err != nil {
			log.Error().Err(err).Msg("failed to retrieve user")
			view.RedirectOnError(w, r, r.URL.Path, err.Error())
			return
		}

		if err := ac.userService.DeleteByUUID(ctx, userUUID); err != nil {
			log.Error().Err(err).Msg("failed to delete user")
			view.RedirectOnError(w, r, r.URL.Path, err.Error())
			return
		}

		if r.Header.Get(htmx.HeaderRequest) == "true" {
			w.Header().Set(htmx.HeaderRetarget, "#user-row-"+userUUID)
			w.Header().Set(htmx.HeaderReswap, "outerHTML")
			w.Header().Set(htmx.HeaderTrigger, "modal:close")
			return
		}

		view.PutFlashSuccess(w, fmt.Sprintf("user %q has been successfully deleted", userToDelete.Email))
		http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
	}
}

// handleUserEditView renders the user edition form.
//
// On an htmx request, it responds with only the form fragment, meant to be
// loaded into the user list page's edit modal. On a plain request, it
// renders the full page as usual, so the URL stays independently navigable.
func (ac *adminController) handleUserEditView() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userUUID := chi.URLParam(r, "uuid")

		userToEdit, err := ac.userService.ByUUID(ctx, userUUID)
		if err != nil {
			log.Error().Err(err).Msg("failed to retrieve user")
			view.RedirectOnError(w, r, r.URL.Path, err.Error())
			return
		}

		if r.Header.Get(htmx.HeaderRequest) == "true" {
			formData := map[string]any{"User": userToEdit, "InModal": true}
			if err := ac.adminUserEditView.RenderTemplate(w, "userEditForm", formData); err != nil {
				log.Error().Err(err).Msg("failed to render user edit form fragment")
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
			}
			return
		}

		viewData := view.Data{
			Title:   fmt.Sprintf("Edit user: %s", userToEdit.NickName),
			Content: userToEdit,
		}
		ac.adminUserEditView.Render(w, r, viewData)
	}
}

// handleUserEdit processes the user edition form.
//
// On success:
//   - htmx request: re-renders the user's row and retargets/reswaps the
//     response into it (outerHTML), and fires a "modal:close" client-side
//     event so the user list page's edit modal closes.
//   - plain request: flash + redirect to the referring page, as before.
//
// On error, it falls back to the same flash+redirect (or HX-Redirect, for
// htmx requests) behavior used throughout this file.
func (ac *adminController) handleUserEdit() func(w http.ResponseWriter, r *http.Request) {
	type userEditForm struct {
		Email       string `schema:"email"`
		NickName    string `schema:"nick_name"`
		DisplayName string `schema:"display_name"`
		Password    string `schema:"password"`
		IsAdmin     bool   `schema:"is_admin"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userUUID := chi.URLParam(r, "uuid")

		var form userEditForm
		if err := decodeForm(r, &form); err != nil {
			log.Error().Err(err).Msg("failed to parse user edition form")
			view.RedirectOnError(w, r, r.URL.Path, err.Error())
			return
		}

		editedUser := user.User{
			UUID:        userUUID,
			Email:       form.Email,
			NickName:    form.NickName,
			DisplayName: form.DisplayName,
			Password:    form.Password,
			IsAdmin:     form.IsAdmin,
		}

		if err := ac.userService.Update(ctx, editedUser); err != nil {
			log.Error().Err(err).Msg("failed to update user")
			view.RedirectOnError(w, r, r.URL.Path, userFacingError(err))
			return
		}

		// an admin-initiated edit always rewrites the password hash, so revoke the edited user's sessions too
		if err := ac.sessionService.DeleteByUserUUID(ctx, editedUser.UUID); err != nil {
			log.Error().Err(err).Msg("failed to revoke user sessions")
			view.RedirectOnWarning(w, r, r.URL.Path, fmt.Sprintf("user %q was updated, but their other active sessions could not be revoked", editedUser.Email))
			return
		}

		if r.Header.Get(htmx.HeaderRequest) == "true" {
			w.Header().Set(htmx.HeaderRetarget, "#user-row-"+userUUID)
			w.Header().Set(htmx.HeaderReswap, "outerHTML")
			w.Header().Set(htmx.HeaderTrigger, "modal:close")

			if err := ac.adminUserListView.RenderTemplate(w, "userRow", editedUser); err != nil {
				log.Error().Err(err).Msg("failed to render user row fragment")
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
			}
			return
		}

		view.PutFlashSuccess(w, fmt.Sprintf("user %q has been successfully updated", editedUser.Email))
		http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
	}
}
