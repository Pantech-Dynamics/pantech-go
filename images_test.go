package pantech

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const customImageJSON = `{"id":"cimg_1","slug":"cimg_1","name":"web-golden","version":"","zones":["af-abj-1"],"os_family":"linux",
"min_vcpu":1,"min_memory_mb":1024,"visibility":"private","owner":"org","description":"base","status":"available",
"size_bytes":2147483648,"min_disk_gb":25,"source_instance_id":"vm_1","source_snapshot_id":null,"source_image_id":"img_ubuntu",
"created_at":"2026-12-27T10:00:00Z"}`

func TestImagesListFiltersByVisibility(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[`+customImageJSON+`],"next_cursor":null}`))
	c := newTestClientAt(t, rec.srv.URL)
	imgs, err := c.Images.List(context.Background(), &ListImagesParams{Visibility: ImageVisibilityPrivate})
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/images" || r.URL.Query().Get("visibility") != "private" {
		t.Fatalf("sent %s %s", r.Method, r.URL)
	}
	img := imgs[0]
	if len(imgs) != 1 || img.Visibility != "private" || *img.Owner != "org" || *img.Status != ImageStatusAvailable ||
		*img.SizeBytes != 2147483648 || *img.MinDiskGB != 25 || *img.SourceInstanceID != "vm_1" || img.SourceSnapshotID != nil ||
		*img.SourceImageID != "img_ubuntu" || img.CreatedAt == nil || img.OSFamily != "linux" || img.MinMemoryMB != 1024 {
		t.Fatalf("image %+v", img)
	}
	// No params: no query string, the catalogue and custom images.
	rec = newRecorder(t, ok(`{"data":[],"next_cursor":null}`))
	c = newTestClientAt(t, rec.srv.URL)
	if _, err := c.Images.List(context.Background(), nil); err != nil || rec.request(0).URL.RawQuery != "" {
		t.Fatalf("err %v query %q", err, rec.request(0).URL.RawQuery)
	}
}

func TestImagesCreateUpdateDelete(t *testing.T) {
	rec := newRecorder(t,
		status(202, `{"operation_id":"op_1","resource_id":"cimg_1","status":"submitting"}`),
		ok(customImageJSON),
		status(202, `{"operation_id":"op_2","resource_id":"cimg_1","status":"submitting"}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	acc, err := c.Images.Create(ctx, CreateImageRequest{Name: "web-golden", Source: ImageSource{InstanceID: Ptr("vm_1")}})
	if err != nil || acc.ResourceID != "cimg_1" {
		t.Fatalf("accepted %+v err %v", acc, err)
	}
	if want := `{"name":"web-golden","source":{"instance_id":"vm_1"}}`; rec.bodies[0] != want {
		t.Fatalf("create body %s", rec.bodies[0])
	}
	if rec.request(0).Header.Get("Idempotency-Key") == "" {
		t.Fatal("create sent no Idempotency-Key")
	}
	img, err := c.Images.Update(ctx, "cimg_1", UpdateImageRequest{Description: Ptr("base")})
	if err != nil || *img.Description != "base" || rec.bodies[1] != `{"description":"base"}` {
		t.Fatalf("image %+v err %v body %s", img, err, rec.bodies[1])
	}
	if r := rec.request(1); r.Method != "PATCH" || r.URL.Path != "/public/v1/images/cimg_1" {
		t.Fatalf("update sent %s %s", r.Method, r.URL.Path)
	}
	if _, err := c.Images.Delete(ctx, "cimg_1"); err != nil {
		t.Fatal(err)
	}
	if r := rec.request(2); r.Method != "DELETE" || r.URL.Path != "/public/v1/images/cimg_1" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("delete sent %s %s key %q", r.Method, r.URL.Path, r.Header.Get("Idempotency-Key"))
	}
}

func TestImagesErrors(t *testing.T) {
	rec := newRecorder(t,
		status(403, `{"title":"Forbidden","code":"CUSTOM_IMAGES_NOT_ENABLED","detail":"Custom images are not enabled for your organization yet."}`),
		status(422, `{"title":"Invalid","code":"IMAGE_SOURCE_NOT_STOPPED","detail":"The source instance is running. Stop it first."}`),
		status(404, `{"title":"Not found","code":"IMAGE_NOT_FOUND","detail":"No custom image with this id."}`),
		status(409, `{"title":"Conflict","code":"IMAGE_STILL_CREATING","detail":"Wait until it is available."}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	if _, err := c.Images.List(ctx, &ListImagesParams{Visibility: "private"}); !IsCode(err, CodeCustomImagesNotEnabled) {
		t.Fatalf("list: %v", err)
	}
	if _, err := c.Images.Create(ctx, CreateImageRequest{Name: "x", Source: ImageSource{InstanceID: Ptr("vm_1")}}); !IsCode(err, CodeImageSourceNotStopped) {
		t.Fatalf("create: %v", err)
	}
	if _, err := c.Images.Get(ctx, "cimg_other_org"); !IsCode(err, CodeImageNotFound) {
		t.Fatalf("get: %v", err)
	}
	if _, err := c.Images.Delete(ctx, "cimg_1"); !IsCode(err, CodeImageStillCreating) {
		t.Fatalf("delete: %v", err)
	}
}

func TestInstanceCreateWithCustomImageAndUserData(t *testing.T) {
	rec := newRecorder(t, status(202, `{"id":"ord_1"}`))
	c := newTestClientAt(t, rec.srv.URL)
	const script = "#cloud-config\npassword: hunter2-SECRET\n"
	req := CreateInstanceRequest{Name: "web-1", PlanSlug: "individual", ImageID: Ptr("cimg_1"), SSHKeyID: "sshk_1", UserData: Ptr(script)}
	if _, err := c.Instances.Create(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(rec.bodies[0]), &sent); err != nil {
		t.Fatal(err)
	}
	if _, has := sent["image_slug"]; has {
		t.Fatalf("sent an empty image_slug with image_id: %s", rec.bodies[0])
	}
	if sent["image_id"] != "cimg_1" || sent["user_data"] != script {
		t.Fatalf("body %s", rec.bodies[0])
	}
	// The user data is never printed.
	rb := RebuildRequest{ImageID: Ptr("cimg_1"), UserData: Ptr(script)}
	holder := struct{ R *CreateInstanceRequest }{&req}
	for _, s := range []string{fmt.Sprint(req), fmt.Sprintf("%v %+v %#v", req, &req, req), fmt.Sprintf("%+v", holder),
		fmt.Sprintf("%v %+v %#v", rb, &rb, rb)} {
		if strings.Contains(s, "SECRET") || strings.Contains(s, "cloud-config") {
			t.Fatalf("printed the user data: %s", s)
		}
	}
	if s := fmt.Sprint(req); !strings.Contains(s, "UserData: …") || !strings.Contains(s, "web-1") {
		t.Fatalf("String = %s", s)
	}
	if s := fmt.Sprint(RebuildRequest{ImageSlug: Ptr("ubuntu-24-04")}); !strings.Contains(s, "UserData: }") {
		t.Fatalf("String without user data = %s", s)
	}
}

func TestInstanceUserDataFieldsAndErrors(t *testing.T) {
	rec := newRecorder(t,
		ok(`{"id":"vm_1","user_data_present":true,"custom_image_id":"cimg_1"}`),
		status(422, `{"title":"Invalid","code":"VALIDATION_FAILED","detail":"user_data: larger than 10 KiB.","errors":[{"field":"user_data","code":"USER_DATA_TOO_LARGE","message":"larger than 10 KiB"}]}`),
		status(422, `{"title":"Invalid","code":"VALIDATION_FAILED","detail":"image_id: send image_slug or image_id, not both.","errors":[{"field":"image_id","code":"IMAGE_REFERENCE_CONFLICT","message":"send image_slug or image_id, not both"}]}`),
		status(409, `{"title":"Conflict","code":"IMAGE_NOT_AVAILABLE","detail":"The custom image is still being created."}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	vm, err := c.Instances.Get(ctx, "vm_1")
	if err != nil || !vm.UserDataPresent || *vm.CustomImageID != "cimg_1" {
		t.Fatalf("instance %+v err %v", vm, err)
	}
	_, err = c.Instances.Rebuild(ctx, "vm_1", RebuildRequest{UserData: Ptr(strings.Repeat("a", 20000))})
	if e, ok := AsError(err); !ok || !e.HasField("user_data", CodeUserDataTooLarge) {
		t.Fatalf("rebuild: %v", err)
	}
	if strings.Contains(err.Error(), "aaaa") {
		t.Fatal("the error echoed the user data")
	}
	_, err = c.Instances.Create(ctx, CreateInstanceRequest{Name: "x", PlanSlug: "p", ImageSlug: "u", ImageID: Ptr("cimg_1")})
	if e, ok := AsError(err); !ok || !e.HasField("image_id", CodeImageReferenceConflict) {
		t.Fatalf("create: %v", err)
	}
	if _, err := c.Instances.Create(ctx, CreateInstanceRequest{Name: "x", PlanSlug: "p", ImageID: Ptr("cimg_2")}); !IsCode(err, CodeImageNotAvailable) {
		t.Fatalf("create: %v", err)
	}
}
