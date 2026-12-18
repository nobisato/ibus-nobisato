// Hide GNOME's input source indicator ("en"): Nobi's V/E tray icon shows the same state.
// GNOME only shows/hides the indicator button itself, so hiding its panel
// container keeps it hidden.
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';

export default class HideInputIndicator extends Extension {
    enable() {
        Main.panel.statusArea.keyboard?.container.hide();
    }

    disable() {
        Main.panel.statusArea.keyboard?.container.show();
    }
}
