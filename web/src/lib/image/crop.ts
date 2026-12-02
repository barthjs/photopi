/** The width and the height of an image in pixels. */
export type ImageSize = {
  width: number;
  height: number;
};

/** A rectangle inside an image in pixels, from its top left corner. */
export type ImageRect = ImageSize & {
  x: number;
  y: number;
};

/**
 * Returns the largest rectangle with the width to height ratio that is centered in an image of the size,
 * the whole image when it has the ratio already.
 */
export function centerCrop({ width, height }: ImageSize, ratio: number): ImageRect {
  const cropWidth = Math.min(width, Math.round(height * ratio));
  const cropHeight = Math.min(height, Math.round(width / ratio));
  return {
    x: Math.floor((width - cropWidth) / 2),
    y: Math.floor((height - cropHeight) / 2),
    width: cropWidth,
    height: cropHeight,
  };
}
