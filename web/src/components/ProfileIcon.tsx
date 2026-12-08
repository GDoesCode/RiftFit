export default function ProfileIcon({ id, size }: { id: number | null; size: number }) {
  if (id == null) return <div className="icon" style={{ width: size, height: size }} />;
  return (
    <img
      className="icon"
      width={size}
      height={size}
      alt=""
      src={`https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/v1/profile-icons/${id}.jpg`}
    />
  );
}
