// Package extensions holds the Pennsieve extension lookup table and the
// file-name parsing helpers (PennsieveExtension, SplitFileName,
// getFullExtension) shared by the publish workflow and the store layer.
//
// The map values point at file-type tag strings (e.g. "PNG", "Markdown",
// "GenericData") that match the Scala enumeratum encoding for FileType. The
// publish package wraps these strings in its FileType constants.
package extensions

import (
	"path/filepath"
	"strings"
)

// FileTypeMap mirrors com.pennsieve.models.FileExtensions.fileTypeMap.
// Longest-match wins; case-insensitive on the suffix; the literal
// "Dockerfile" entry is matched as a full filename rather than a suffix.
var FileTypeMap = map[string]string{
	".bfannot":      "BFANNOT",
	".bfts":         "BFTS",
	".png":          "PNG",
	".jpg":          "JPEG",
	".jpeg":         "JPEG",
	".jp2":          "JPEG2000",
	".jpx":          "JPEG2000",
	".lsm":          "LSM",
	".ndpi":         "NDPI",
	".oib":          "OIB",
	".oif":          "OIF",
	".ome.tiff":     "OMETIFF",
	".ome.tif":      "OMETIFF",
	".ome.tf2":      "OMETIFF",
	".ome.tf8":      "OMETIFF",
	".ome.btf":      "OMETIFF",
	".ome.xml":      "OMETIFF",
	".brukertiff.gz": "BRUKERTIFF",
	".tiff":         "TIFF",
	".tif":          "TIFF",
	".gif":          "GIF",
	".ai":           "AdobeIllustrator",
	".svg":          "AdobeIllustrator",
	".nd2":          "Nikon",
	".lif":          "Leica",
	".ims":          "Imaris",
	".txt":          "Text",
	".text":         "Text",
	".rtf":          "Text",
	".html":         "HTML",
	".htm":          "HTML",
	".csv":          "CSV",
	".pdf":          "PDF",
	".doc":          "MSWord",
	".docx":         "MSWord",
	".json":         "Json",
	".xls":          "MSExcel",
	".xlsx":         "MSExcel",
	".xml":          "XML",
	".tsv":          "TSV",
	".ppt":          "PowerPoint",
	".pptx":         "PowerPoint",
	".mat":          "MAT",
	".mex":          "MAT",
	".m":            "MATLAB",
	".fig":          "MatlabFigure",
	".mef":          "MEF",
	".mefd.gz":      "MEF3",
	".edf":          "EDF",
	".bdf":          "BDF",
	".tdm":          "TDMS",
	".tdms":         "TDMS",
	".lay":          "Persyst",
	".dat":          "Persyst",
	".nex":          "NeuroExplorer",
	".nex5":         "NeuroExplorer",
	".smr":          "Spike2",
	".e":            "Nicolet",
	".continuous":   "OpenEphys",
	".spikes":       "OpenEphys",
	".events":       "OpenEphys",
	".openephys":    "OpenEphys",
	".nev":          "NEV",
	".ns1":          "NEV",
	".ns2":          "NEV",
	".ns3":          "NEV",
	".ns4":          "NEV",
	".ns5":          "NEV",
	".ns6":          "NEV",
	".nf3":          "NEV",
	".moberg.gz":    "MobergSeries",
	".feather":      "Feather",
	".tab":          "BIODAC",
	".acq":          "BioPAC",
	".rhd":          "Intan",
	".ibw":          "IVCurveData",
	".adicht":       "LabChart",
	".adidat":       "LabChart",
	".ncs":          "Neuralynx",
	".pgf":          "PatchMaster",
	".pul":          "PatchMaster",
	".abf":          "PClamp",
	".dcm":          "DICOM",
	".dicom":        "DICOM",
	".nii":          "NIFTI",
	".nii.gz":       "NIFTI",
	".nifti":        "NIFTI",
	".roi":          "ROI",
	".swc":          "SWC",
	".mgh":          "MGH",
	".mgz":          "MGH",
	".mgh.gz":       "MGH",
	".mnc":          "MINC",
	".img":          "ANALYZE",
	".hdr":          "ANALYZE",
	".afni":         "AFNI",
	".brik":         "AFNIBRIK",
	".head":         "AFNIBRIK",
	".lh":           "FreesurferSurface",
	".rh":           "FreesurferSurface",
	".curv":         "FreesurferSurface",
	".eps":          "EPS",
	".ps":           "EPS",
	".svs":          "Aperio",
	".czi":          "CZI",
	".mov":          "MOV",
	".mp4":          "MP4",
	".ogg":          "OGG",
	".ogv":          "OGG",
	".webm":         "WEBM",
	".avi":          "AVI",
	".mph":          "COMSOL",
	".sldasm":       "SolidWorks",
	".slddrw":       "SolidWorks",
	".hdf":          "HDF",
	".hdf4":         "HDF",
	".hdf5":         "HDF5",
	".h5":           "HDF5",
	".h4":           "HDF",
	".he2":          "HDF",
	".he5":          "HDF",
	".mpj":          "Minitab",
	".mtw":          "Minitab",
	".mgf":          "Minitab",
	".nwb":          "NeuroDataWithoutBorders",
	".rdata":        "RData",
	".zip":          "ZIP",
	".tar":          "ZIP",
	".tar.gz":       "ZIP",
	".fcs":          "FCS",
	".bam":          "BAM",
	".bcl":          "BAM",
	".bcl.gz":       "BAM",
	".fasta":        "FASTA",
	".fastq":        "FASTQ",
	".vcf":          "VariantData",
	".cram":         "CRAM",
	".aedt":         "Ansys",
	".cpp":          "CPlusPlus",
	".js":           "Javascript",
	".md":           "Markdown",
	".hoc":          "Neuron",
	".mod":          "Neuron",
	".py":           "Python",
	".r":            "R",
	".sh":           "Shell",
	".tcsh":         "Shell",
	".bash":         "Shell",
	".zsh":          "Shell",
	".yaml":         "YAML",
	".yml":          "YAML",
	".data":         "Data",
	".bin":          "Data",
	".raw":          "Data",
	"Dockerfile":    "Docker",
	".ipynb":        "Jupyter",
}

// PennsieveExtension returns the longest FileTypeMap key that the lowercased
// fileName ends with, or "" if none. Mirrors getPennsieveExtension.
func PennsieveExtension(fileName string) string {
	lower := strings.ToLower(fileName)
	best := ""
	for ext := range FileTypeMap {
		if !strings.HasPrefix(ext, ".") {
			// "Dockerfile" — full name match
			if lower == strings.ToLower(ext) && len(ext) > len(best) {
				best = ext
			}
			continue
		}
		if strings.HasSuffix(lower, ext) && len(ext) > len(best) {
			best = ext
		}
	}
	return best
}

// SplitFileName returns (baseName, extension), where extension is the longest
// known Pennsieve extension (with leading '.') and baseName is everything
// else. Mirrors com.pennsieve.core.utilities.splitFileName.
func SplitFileName(fileName string) (string, string) {
	ext := PennsieveExtension(fileName)
	base := fileName
	if ext != "" {
		base = fileName[:len(fileName)-len(ext)]
	}
	base = filepath.Base(base)
	if base == string(filepath.Separator) {
		base = ""
	}
	return base, ext
}

// GetFullExtension mirrors com.pennsieve.models.Utilities.getFullExtension:
// returns the longest Pennsieve extension (without leading '.') if any,
// otherwise the trailing token after the last '.', otherwise "".
func GetFullExtension(fileName string) string {
	if pe := PennsieveExtension(fileName); pe != "" {
		return strings.TrimPrefix(pe, ".")
	}
	if i := strings.LastIndex(fileName, "."); i >= 0 && i < len(fileName)-1 {
		return fileName[i+1:]
	}
	return ""
}

// HasFullExtension reports whether the file name has any recognized
// extension (Pennsieve map first, falling back to anything after the last
// '.'). Mirrors getFullExtension(_).isDefined.
func HasFullExtension(fileName string) bool {
	return GetFullExtension(fileName) != ""
}
