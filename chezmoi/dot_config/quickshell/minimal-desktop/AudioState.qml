import Quickshell
import Quickshell.Services.Pipewire

Scope {
    id: state

    signal adjusted()

    readonly property PwNode sink: Pipewire.defaultAudioSink
    readonly property PwNodeAudio audio: sink?.audio ?? null
    readonly property var reading: audio && audio.volumes.length > 0 ? ({
        sinkId: sink.id,
        volume: Math.round(audio.volume * 100),
        muted: audio.muted
    }) : null
    property var previousReading: null

    PwObjectTracker {
        objects: state.sink ? [state.sink] : []
    }

    onReadingChanged: {
        const previous = previousReading
        previousReading = reading
        if (reading && previous && reading.sinkId === previous.sinkId
                && (reading.volume !== previous.volume || reading.muted !== previous.muted))
            adjusted()
    }
}
