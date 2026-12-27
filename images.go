package pantech

import (
	"context"
	"net/url"
)

// ImagesService lists images and manages your organization's custom images:
// private images made from one of your servers, so new instances can be
// launched from them with CreateInstanceRequest.ImageID or
// RebuildRequest.ImageID. Custom images are available to organizations they
// are enabled for; elsewhere their routes answer 403
// CUSTOM_IMAGES_NOT_ENABLED.
type ImagesService struct{ c *Client }

func imagePath(imageID string) string { return "/images/" + url.PathEscape(imageID) }

// List lists images: GET /images. With no params it lists the catalogue and,
// where custom images are enabled, your custom images. Visibility `private`
// lists only custom images.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *ImagesService) List(ctx context.Context, params *ListImagesParams, opts ...RequestOption) ([]Image, error) {
	return listAll[Image](ctx, s.c, "/images", params.values(), opts...)
}

// Get gets one image: GET /images/{image_id}. imageID is a custom image's
// `cimg_…` or a catalogue image's `img_…`. Another organization's image is
// 404 IMAGE_NOT_FOUND, like a deleted one.
// Scope: read.
func (s *ImagesService) Get(ctx context.Context, imageID string, opts ...RequestOption) (*Image, error) {
	var out Image
	if err := s.c.Do(ctx, "GET", imagePath(imageID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create makes a custom image from a stopped instance or a snapshot of an
// instance's main disk: POST /images. It answers 202 with the operation; its
// ResourceID is the new image's id, which is `creating` until it is
// `available`. Remove secrets and machine-specific files from the server
// before imaging it. Encrypted, Windows and copied servers cannot be imaged.
// The stored image is billed per GiB-month at the snapshot rate.
// Scope: write.
func (s *ImagesService) Create(ctx context.Context, req CreateImageRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/images", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update renames a custom image or changes its description:
// PATCH /images/{image_id}.
// Scope: write.
func (s *ImagesService) Update(ctx context.Context, imageID string, req UpdateImageRequest, opts ...RequestOption) (*Image, error) {
	var out Image
	if err := s.c.Do(ctx, "PATCH", imagePath(imageID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a custom image: DELETE /images/{image_id}. Instances
// already launched from it keep running. An image still being made is 409
// IMAGE_STILL_CREATING. Destructive: an AI app's key needs the delete scope.
// Scope: write.
func (s *ImagesService) Delete(ctx context.Context, imageID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", imagePath(imageID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
