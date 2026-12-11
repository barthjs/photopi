export type FontResponse = {
  // The file name of an uploaded font, or "system:" and the PostScript name
  // of a font that comes with the application or with the operating system.
  name: string;
  family: string;
  style: string;
  // A font that comes with the application or with the operating system, which cannot be deleted
  system: boolean;
  // The font a new text starts with, which the print also uses in place of a missing font
  default: boolean;
  // The extent above and below the baseline at a font size of 1, which places the lines of a text like the print
  ascent: number;
  descent: number;
};
