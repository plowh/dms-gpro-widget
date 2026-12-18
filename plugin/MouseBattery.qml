import QtQuick
import Quickshell.Io
import qs.Common
import qs.Widgets
import qs.Modules.Plugins

PluginComponent {
    id: root

    property int percent: -1
    readonly property string label: percent < 0 ? "--" : percent + "%"

    Process {
        id: battProc
        command: ["sh", "-c", "exec \"$HOME/.local/bin/gpro-battery\""]
        stdout: StdioCollector {
            onStreamFinished: {
                const n = parseInt(text.trim())
                root.percent = isNaN(n) ? -1 : n
            }
        }
    }

    Timer {
        interval: 60000
        running: true
        repeat: true
        triggeredOnStart: true
        onTriggered: battProc.running = true
    }
horizontalBarPill: Component {
    Row {
        spacing: Theme.spacingS
        DankIcon {
            name: "mouse"
            size: root.iconSize
            color: Theme.surfaceText
            anchors.verticalCenter: parent.verticalCenter
        }
        StyledText {
            text: root.label
            font.pixelSize: root.textSize
            anchors.verticalCenter: parent.verticalCenter
        }
    }
}

verticalBarPill: Component {
    Column {
        spacing: Theme.spacingXS
        DankIcon {
            name: "mouse"
            size: root.iconSize
            color: Theme.surfaceText
            anchors.horizontalCenter: parent.horizontalCenter
        }
        StyledText {
            text: root.label
            font.pixelSize: root.textSize
            anchors.horizontalCenter: parent.horizontalCenter
        }
    }
}
}
