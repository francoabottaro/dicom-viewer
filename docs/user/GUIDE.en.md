# Viewer user guide · REQ-055–073

[Español](GUIDE.es.md) · [Documentation index](../README.md)

The viewer opens original DICOM files read-only and works offline. See [compatibility and limitations](../reference/COMPATIBILITY.md) for verified platforms and formats.

## Welcome and recent studies

From the Welcome header, use **ES / EN** to change the language. Fyne stores that choice. Use **File → Home** to return to the language controls. The app uses a dark theme throughout.

- **Open folder** can include subfolders. **Open ZIP** displays valid ZIP files with the `.zip` extension regardless of case, together with folders for navigation. Ctrl/Cmd+O opens files, Ctrl/Cmd+Shift+O opens folders, and the background context menu opens DICOM files or DICOMDIR. Drag and drop is also available.
- Ctrl/Cmd+F focuses the Welcome search. Search updates as you type and matches patient, study, modality and source, such as Folder or ZIP. Sort by last opened, study date or title in A–Z or Z–A order. **Favorites only** combines with search. Recents scroll within the window and the footer counts the filtered results.
- **Group by patient** combines sources with the same patient identifier and issuer and compatible demographics. The first header opens by default. Click any header to collapse or expand it. When identity cannot be confirmed, sources with the same DICOM name and age at the time of the study can appear under **Possible match**. Different ages or conflicting identity details keep sources separate. Click the header to collapse the group. The header’s trash icon opens **Delete patient** and shows how many group entries will be removed from recents. Use each row’s pencil to edit or remove just that entry. Folders and ZIPs containing several studies open the viewer's study picker.
- Click a study or press Enter to open the selected source. The star toggles its favorite status. Use the context menu to locate a moved source and retain its alias, favorite and date.

## Names, disconnected sources and privacy

The study pencil edits the recent study's alias. The patient pencil edits the display name in Welcome. Clearing the field restores the original name. **Delete study** removes that entry from recents. **Delete patient** removes all associated recent entries, including entries hidden by filters. Both actions ask for confirmation, save immediately and preserve the DICOM files.

## File and folder picker

A single click selects an entry; double-click or Enter enters a folder. Open confirms the selected folder or marked files; double-clicking a file also opens it.

## Open, browse and transport studies

Open files, folders, ZIP or DICOMDIR from File, pass paths as arguments or drag them onto the window. External sources remain in place until you explicitly copy them. Open folder can include subfolders; Open file accepts multiple files. Hidden files/folders and directories named index are skipped. **File → Home** returns to the welcome screen in the same window.

**File → Add to library** reviews selection, count and space before copying. Keep a complete ZIP or explicitly allow extracting selected instances. **My library** discovers originals in studies/: copy files there and refresh, or choose another library root. The explorer lists both external and local library series. Removing a recent entry or closing a view preserves the original files.

**Export study** accepts an image, series, study or several studies. **Create portable package** includes a local viewer for the chosen target. DICOM copies retain identifiable data and ordinary ZIP archives are not encrypted. See [storage and read-only media](../reference/PORTABILITY.md) before using a temporary library.

## Explore and compare

In **Layout** or **View → Layout**, each 2D layout name has a diagram next to it. The boxes show where each pane will appear. Choose **3 panes · 1 left / 2 right** for a full-height pane on the left and two stacked panes on the right. Select a pane and then choose the series to display there. Double-click a pane to expand it, and double-click again to restore the layout.

The **DICOM Explorer** on the left shows how many series match the current filters. Each series has a vertical card with a thumbnail from a central slice, the slice count on the image and the name below. Cards are grouped by date in a scrollable list. Search includes metadata and paths, including ZIP members. Click a destination pane, then a series to load it there. The left arrow hides the explorer, and the right arrow shows it. Select slices in the right filmstrip. The Up and Down buttons scroll the filmstrip.

When series are found in subfolders, use **All folders** to choose a location on disk or inside a ZIP. Selecting a series opens an image from that folder and lets you browse the entire series. To discover all subfolders on disk, navigate to the parent folder, check **Include subfolders**, and click **Open current folder**. Use **Open selected folder** to open a highlighted subfolder.

Use **View → Compare folders → Choose comparison folder…** to select the root. **Compare subfolders** shows one image per subfolder, up to four. **Compare images in folder** shows up to four images from that level in study and series order. Two images use two panes, and three or four use a 2 × 2 grid. Each pane identifies the folder and file. Use the mouse wheel or arrow keys to browse the assigned group or, outside folder comparison, the active series.

Navigation preserves zoom, pan, manual window/level and inversion for that series, keeping the previous image visible until the next is ready. **Reset** restores the initial presentation. There is no autoplay. Low power mode disables neighboring-slice preparation.

## Language

The **ES / EN** selector in Welcome changes the interface language immediately and saves it in the user's Fyne preferences. It does not change DICOM names, pixels, identifiers, tabs, zoom or measurements. Manufacturer preset names remain unchanged; application presets are localized. Both dictionaries are embedded and work offline.

## Desktop and tools

The toolbar groups file and preset actions, image controls, and analysis tools. The last group includes measurements, MPR 2D, MPR 3D, layout and fullscreen. The footer contains Pan and zoom with its actual percentage. The activity indicator appears while work is in progress. The logarithmic slider is relative to the initial fit; its percentage matches the effective HUD scale. MPR 2D has Single zoom and Shared zoom buttons. Toolbar and footer buttons use icons with hover labels. File → Home keeps its text labels. Both modes can also be opened from View.

The four-corner HUD shows patient, acquisition, frame/zoom/window, the value under the pointer and series data. Missing values use —; HU appears only when declared by the transform. Rulers follow spacing/zoom; anatomical orientation follows rotation and flips.

Display settings group WW/WC and original presentation; LUT/VOI and Advanced Options (index inversion/ramp); synchronization and shortcuts. LUTs and VOI functions are always accessible. Custom menus start below the tabs and scroll internally when space is limited.

## Closing and reopening views

The **×** button removes a view and cancels its render/build. **The study remains in the session**: click its card in Open Studies/All Studies to reopen a tab without indexing again. Closing the last tab leaves an empty viewport and an accessible explorer. It does not clear the catalog, recent studies, favorites or originals. The image cache remains byte-limited: evicted images must be decoded again. Exiting the application releases the whole session. This explicitly replaces the automatic unloading behavior of REQ-062.

## Help and tutorials

A tooltip appears next to a tool after **300 ms** of hovering and hides **120 ms** after you leave it. Activating or focusing a control shows help immediately. The tooltip uses up to two lines and fits below, above or beside the control. **Low power** mode uses one line and adds an ellipsis if the text does not fit. The viewer preserves focus, keyboard shortcuts and image framing. Toolbar menus show help on hover and focus. Native menus show descriptions when an option is activated.

**View → Navigation tutorial / Measurement tutorial** opens two bilingual walkthroughs with Previous, Next and a visible **Skip** on every step. They are docked at the bottom, above the footer and outside the image; closing them returns that space to the viewer. You can practice in the interface; the tutorial does not change studies or create annotations automatically. Skipping or finishing saves the preference, and either tutorial can always be reopened from View. They do not launch automatically during reading.

## Measurements and annotations

For 2D measurements, choose Distance, Angle or Arrow and place two points (three for Angle). With **Rectangle area**, mark opposite corners to calculate the area in mm² using the available spacing or in px². A complete provisional mark appears. Press **Enter**, start another mark or move to a different slice to confirm it. If you leave a slice before placing all points, the unfinished mark is discarded. Text uses its confirmation dialog. **Escape** removes the first point of the current measurement or returns a complete provisional mark to drawing. **Delete** clears all measurements and the current draft on the active slice. Measurements on other slices are preserved. These keys remain available to text entries while typing.

With Pan or another tool outside drawing mode, click a mark to select it. Right-click it and use **Measurement color** to change only that mark's color, or **Delete measurement** to remove it. Text retains content/background editing. Points are stored in original slice image coordinates: zoom, pan, rotation, window/level and resizing only change their projection. MPR measurements are not supported yet; use the 2D tab. Confirmed marks are kept in session memory per image and version. Browsing forward/backward preserves them, and returning to their original slice restores position and color; they are never projected onto different slices. Closing and reopening a tab in the same session also restores them. Two views of the same image share color/deletion changes. Replacing the original invalidates its marks; exiting the app discards them. The initial annotation budget is 4 MiB with conservative accounting; rejected changes are reported while previous marks are preserved, with no silent eviction. Marks are not written to DICOM files or exported as Structured Reports.

## Presentation, MPR and storage

[Presentation, presets and LUTs](DISPLAY.md) and [orthogonal MPR](MPR.md) cover the specialized tools. [Portability and storage](../reference/PORTABILITY.md) explains the library, FAT32 and read-only media. Preference files and preview limits are described under [history, names and previews](../reference/SOURCES.md#historial-nombres-y-vistas-previas). These reference documents are in Spanish.
