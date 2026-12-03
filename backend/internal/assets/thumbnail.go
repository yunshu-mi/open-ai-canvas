package assets

import "yingce/backend/internal/model"

func LegacyThumbnailObjectKey(objectKey string) string {
	if objectKey == "" {
		return ""
	}
	return objectKey + ".thumbnail.png"
}

// StoredThumbnailObjectKey preserves thumbnails generated before the switch to JPEG.
func StoredThumbnailObjectKey(resource *model.Resource) string {
	if resource.ThumbnailStatus == model.ThumbnailStatusReady && resource.ThumbnailMimeType == "image/png" {
		return LegacyThumbnailObjectKey(resource.ObjectKey)
	}
	return ThumbnailObjectKey(resource.ObjectKey)
}
