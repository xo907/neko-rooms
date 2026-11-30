// Low latency: browsers hold back video to even out the network, more and more
// after every hiccup. A room is remote control, ask for as little as possible.
(function () {
  var Peer = window.RTCPeerConnection;
  if (!Peer || !Peer.prototype) return;

  function eager(receiver) {
    try {
      if ('jitterBufferTarget' in receiver) receiver.jitterBufferTarget = 0;
      else if ('playoutDelayHint' in receiver) receiver.playoutDelayHint = 0;
    } catch (e) { /* not supported */ }
  }

  var set = Peer.prototype.setRemoteDescription;
  Peer.prototype.setRemoteDescription = function () {
    var pc = this;
    if (!pc.__nrEager) {
      pc.__nrEager = true;
      // sound too, the browser keeps both in sync and waits for the slower one
      pc.addEventListener('track', function (e) { eager(e.receiver); });
    }
    return set.apply(pc, arguments);
  };
})();
