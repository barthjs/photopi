import type { Bounds, Point, Size } from '@/lib/editor/geometry';
import { spacingTargets, type Gap } from '@/lib/editor/spacing';

/**
 * How close a dragged item has to come to a target to snap onto it, in pixels of the screen.
 * The editor divides it by its scale, so the reach stays the same at every zoom.
 */
export const SNAP_DISTANCE = 8;

/** A straight line between two points. */
export type Segment = [start: Point, end: Point];

/** The corners and edges a dragged point can snap onto. */
export type PointTargets = {
  corners: Point[];
  edges: Segment[];
};

/** The vertical lines at x and the horizontal lines at y that edges and centers align to. */
export type AxisTargets = {
  x: number[];
  y: number[];
};

/** A vertical line at a value of x or a horizontal line at a value of y. */
export type SnapLine = {
  axis: 'x' | 'y';
  value: number;
};

/**
 * What the editor shows of a drag: the point snapped onto,
 * the lines aligned to, and the distances to the neighbors.
 */
export type SnapFeedback = {
  point: Point | null;
  lines: SnapLine[];
  gaps: Gap[];
};

/** Where a dragged point lands and what it snapped onto. */
export type SnapResult = {
  // The position the dragged point snaps to, or the point itself without a target in reach
  point: Point;
  // The corner or the point on an edge it snapped to, or null
  target: Point | null;
  distance: number;
};

/** Returns the feedback of a drag that snapped to nothing. */
export function noSnap(): SnapFeedback {
  return {
    point: null,
    lines: [],
    gaps: [],
  };
}

/**
 * Returns the lines of a grid with the given distance across content, starting at its top left corner,
 * which items snap to while the grid shows.
 */
export function gridTargets(content: Size, step: number): AxisTargets {
  if (!(step > 0)) {
    return {
      x: [],
      y: [],
    };
  }
  const lines = (length: number): number[] =>
    Array.from(
      {
        length: Math.floor(length / step) + 1,
      },
      (_, index) => index * step,
    );
  return {
    x: lines(content.width),
    y: lines(content.height),
  };
}

/**
 * Collects the edges and centers of the given bounds and of the content,
 * so items can be aligned with each other and with the middle and the border of the content.
 */
export function boundsTargets(list: readonly Bounds[], content: Size): AxisTargets {
  const x = new Set<number>([0, content.width / 2, content.width]);
  const y = new Set<number>([0, content.height / 2, content.height]);
  for (const bounds of list) {
    x.add(bounds.minX);
    x.add((bounds.minX + bounds.maxX) / 2);
    x.add(bounds.maxX);
    y.add(bounds.minY);
    y.add((bounds.minY + bounds.maxY) / 2);
    y.add(bounds.maxY);
  }
  return {
    x: [...x],
    y: [...y],
  };
}

/** Combines the lines of several sources of targets. */
export function mergeTargets(...sources: readonly AxisTargets[]): AxisTargets {
  return {
    x: sources.flatMap((source) => source.x),
    y: sources.flatMap((source) => source.y),
  };
}

/** Projects a point onto a segment, clamped to its ends. */
export function closestPointOnSegment(point: Point, [start, end]: Segment): Point {
  const dx = end.x - start.x;
  const dy = end.y - start.y;
  const lengthSquared = dx * dx + dy * dy;
  if (lengthSquared === 0) return start;

  const t = ((point.x - start.x) * dx + (point.y - start.y) * dy) / lengthSquared;
  const clamped = Math.min(1, Math.max(0, t));
  return {
    x: start.x + clamped * dx,
    y: start.y + clamped * dy,
  };
}

/**
 * Moves a point onto the nearest target corner within reach, or else onto the nearest edge,
 * so two items touch exactly at their corners.
 */
export function snapPoint(point: Point, targets: PointTargets, maxDistance: number): SnapResult {
  let best: SnapResult = {
    point,
    target: null,
    distance: Infinity,
  };

  for (const corner of targets.corners) {
    const distance = distanceBetween(point, corner);
    if (distance <= maxDistance && distance < best.distance) {
      best = {
        point: corner,
        target: corner,
        distance,
      };
    }
  }
  if (best.target) return best;

  for (const edge of targets.edges) {
    const projected = closestPointOnSegment(point, edge);
    const distance = distanceBetween(point, projected);
    if (distance <= maxDistance && distance < best.distance) {
      best = {
        point: projected,
        target: projected,
        distance,
      };
    }
  }
  return best;
}

/**
 * Finds the shift that snaps the closest of several points moved together onto a target.
 * It returns no shift without a target in reach.
 */
export function snapOffset(
  points: readonly Point[],
  targets: PointTargets,
  maxDistance: number,
): { offset: Point; target: Point | null } {
  let best: SnapResult | null = null;
  let from: Point | null = null;

  for (const point of points) {
    const result = snapPoint(point, targets, maxDistance);
    if (result.target && (!best || result.distance < best.distance)) {
      best = result;
      from = point;
    }
  }

  if (!best || !from) {
    return {
      offset: {
        x: 0,
        y: 0,
      },
      target: null,
    };
  }
  return {
    offset: {
      x: best.point.x - from.x,
      y: best.point.y - from.y,
    },
    target: best.target,
  };
}

/**
 * Finds the shift that moves the closest of several values moved together onto a target line.
 * It returns no shift and no line without a target in reach.
 */
export function snapValue(
  values: readonly number[],
  targets: readonly number[],
  maxDistance: number,
): { delta: number; line: number | null } {
  let delta = 0;
  let line: number | null = null;
  let distance = Infinity;

  for (const value of values) {
    for (const target of targets) {
      const current = Math.abs(target - value);
      if (current <= maxDistance && current < distance) {
        distance = current;
        delta = target - value;
        line = target;
      }
    }
  }
  return {
    delta,
    line,
  };
}

/**
 * Finds the shift that aligns the left edge, the center, or the right edge of moved bounds with a vertical line,
 * and the top edge, the middle, or the bottom edge with a horizontal line.
 * Where both axes snap, the lines cross at the point the feedback marks.
 */
export function snapBounds(
  bounds: Bounds,
  targets: AxisTargets,
  maxDistance: number,
): { offset: Point; feedback: SnapFeedback } {
  const x = snapValue(
    [bounds.minX, (bounds.minX + bounds.maxX) / 2, bounds.maxX],
    targets.x,
    maxDistance,
  );
  const y = snapValue(
    [bounds.minY, (bounds.minY + bounds.maxY) / 2, bounds.maxY],
    targets.y,
    maxDistance,
  );
  return {
    offset: {
      x: x.delta,
      y: y.delta,
    },
    feedback: axisFeedback(x.line, y.line),
  };
}

/** The lines a moved selection aligns with and the bounds of the elements it keeps even gaps to. */
export type MoveTargets = {
  axes: AxisTargets;
  others: readonly Bounds[];
};

/**
 * Snaps moved bounds by the offset they moved from their start and returns the snapped offset with what they aligned with.
 * The edges and the center align with the lines in reach, and an axis that aligns with nothing keeps even gaps to the neighbors.
 * A move constrained to one axis does not leave it for a snap.
 */
export function snapMove(
  initial: Bounds,
  offset: Point,
  targets: MoveTargets,
  maxDistance: number,
  constrained: boolean,
): { offset: Point; feedback: SnapFeedback } {
  const moved = {
    minX: initial.minX + offset.x,
    maxX: initial.maxX + offset.x,
    minY: initial.minY + offset.y,
    maxY: initial.maxY + offset.y,
  };
  const aligned = snapBounds(moved, targets.axes, maxDistance);
  const spacing = spacingTargets(moved, targets.others);
  const evenX = snapValue([moved.minX], spacing.x, maxDistance);
  const evenY = snapValue([moved.minY], spacing.y, maxDistance);
  const alignedX = aligned.feedback.lines.some((line) => line.axis === 'x');
  const alignedY = aligned.feedback.lines.some((line) => line.axis === 'y');
  const keepX = constrained && offset.x === 0;
  const keepY = constrained && offset.y === 0;
  return {
    offset: {
      x: keepX ? 0 : offset.x + (alignedX ? aligned.offset.x : evenX.delta),
      y: keepY ? 0 : offset.y + (alignedY ? aligned.offset.y : evenY.delta),
    },
    feedback: aligned.feedback,
  };
}

/** Returns the snap reach in units of the content for a zoom of scale screen pixels per unit. */
export function snapReach(scale: number): number {
  return scale > 0 ? SNAP_DISTANCE / scale : SNAP_DISTANCE;
}

/**
 * Moves a point onto the vertical and the horizontal line within reach,
 * so a point can be aligned with edges and centers it does not touch.
 */
export function snapPointToAxes(
  point: Point,
  targets: AxisTargets,
  maxDistance: number,
): { point: Point; feedback: SnapFeedback } {
  const x = snapValue([point.x], targets.x, maxDistance);
  const y = snapValue([point.y], targets.y, maxDistance);
  return {
    point: {
      x: point.x + x.delta,
      y: point.y + y.delta,
    },
    feedback: axisFeedback(x.line, y.line),
  };
}

/** Shows the lines a drag aligned to, with the point where they cross if both axes snapped. */
export function axisFeedback(x: number | null, y: number | null): SnapFeedback {
  const lines: SnapLine[] = [];
  if (x !== null) {
    lines.push({
      axis: 'x',
      value: x,
    });
  }
  if (y !== null) {
    lines.push({
      axis: 'y',
      value: y,
    });
  }
  return {
    point:
      x !== null && y !== null
        ? {
            x,
            y,
          }
        : null,
    lines,
    gaps: [],
  };
}

/** Returns the distance between two points. */
function distanceBetween(a: Point, b: Point): number {
  return Math.hypot(a.x - b.x, a.y - b.y);
}
